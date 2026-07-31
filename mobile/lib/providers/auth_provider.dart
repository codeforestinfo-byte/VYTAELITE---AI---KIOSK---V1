import 'dart:async';
import 'dart:developer';
import 'package:flutter/foundation.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_dotenv/flutter_dotenv.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:google_sign_in/google_sign_in.dart';
import 'package:supabase_flutter/supabase_flutter.dart';
import '../services/api_service.dart';
import 'api_provider.dart';

const _tokenKey = 'vyta_jwt_token';
const _emailKey = 'vyta_user_email';
const _nameKey = 'vyta_user_name';

class UserProfile {
  final String email;
  final String? fullName;

  const UserProfile({required this.email, this.fullName});
}

enum AuthStatus { initial, authenticated, unauthenticated }

class AuthState {
  final AuthStatus status;
  final UserProfile? user;
  final String? error;

  const AuthState({this.status = AuthStatus.initial, this.user, this.error});

  AuthState copyWith({
    AuthStatus? status,
    UserProfile? user,
    String? error,
    bool clearError = false,
  }) {
    return AuthState(
      status: status ?? this.status,
      user: user ?? this.user,
      error: clearError ? null : (error ?? this.error),
    );
  }
}

class AuthNotifier extends StateNotifier<AuthState> {
  final ApiService _api;
  final FlutterSecureStorage _storage = const FlutterSecureStorage();

  AuthNotifier(this._api) : super(const AuthState()) {
    _init();
  }

  Future<void> _init() async {
    final token = await _storage.read(key: _tokenKey);
    if (token != null && token.isNotEmpty) {
      _api.setAuthToken(token);
      try {
        final user = await _api.getCurrentUser();
        final email = user['email'] as String? ?? '';
        final name = user['full_name'] as String?;
        state = AuthState(
          status: AuthStatus.authenticated,
          user: UserProfile(email: email, fullName: name),
        );
        return;
      } catch (_) {
        await _storage.delete(key: _tokenKey);
        await _storage.delete(key: _emailKey);
        await _storage.delete(key: _nameKey);
        _api.clearAuthToken();
      }
    }
    state = const AuthState(status: AuthStatus.unauthenticated);
  }

  Future<void> signUp(String email, String password, {String? fullName}) async {
    state = state.copyWith(status: AuthStatus.initial);
    try {
      final response = await _api.signUp(email, password, fullName: fullName);
      final token = response['access_token'] as String?;
      if (token != null) {
        await _saveSession(token, email, fullName);
        state = AuthState(
          status: AuthStatus.authenticated,
          user: UserProfile(email: email, fullName: fullName),
        );
      } else {
        final detail = response['detail'] as String? ?? 'Registration failed. Please try again.';
        state = AuthState(status: AuthStatus.unauthenticated, error: detail);
      }
    } catch (e) {
      state = AuthState(status: AuthStatus.unauthenticated, error: _parseError(e));
    }
  }

  Future<void> signIn(String email, String password) async {
    state = state.copyWith(status: AuthStatus.initial);
    try {
      final response = await _api.signIn(email, password);
      final token = response['access_token'] as String;
      await _saveSession(token, email, null);
      state = AuthState(
        status: AuthStatus.authenticated,
        user: UserProfile(email: email),
      );
    } catch (e) {
      state = AuthState(status: AuthStatus.unauthenticated, error: _parseError(e));
    }
  }

  Future<void> signInWithGoogle() async {
    state = state.copyWith(status: AuthStatus.initial);
    try {
      final webClientId = dotenv.env['GOOGLE_WEB_CLIENT_ID'] ?? '';
      final googleSignIn = GoogleSignIn(
        scopes: ['email', 'profile'],
        serverClientId: webClientId.isNotEmpty ? webClientId : null,
      );
      await googleSignIn.signOut();
      final googleUser = await googleSignIn.signIn();
      if (googleUser == null) {
        state = const AuthState(status: AuthStatus.unauthenticated);
        return;
      }
      final googleAuth = await googleUser.authentication;
      final idToken = googleAuth.idToken;
      if (idToken == null) {
        state = state.copyWith(error: 'Failed to get Google ID token. Make sure Google Sign-In is configured in Google Cloud Console.');
        return;
      }

      final response = await _api.signInWithGoogle(idToken);
      final token = response['access_token'] as String?;
      if (token == null) {
        state = state.copyWith(error: 'Google authentication failed. No access token received.');
        return;
      }

      final email = googleUser.email;
      final name = googleUser.displayName;
      await _saveSession(token, email, name);
      state = AuthState(
        status: AuthStatus.authenticated,
        user: UserProfile(email: email, fullName: name),
      );
    } catch (e, st) {
      log('Google Sign-In ERROR: $e');
      log('Google Sign-In STACK: $st');
      state = AuthState(status: AuthStatus.unauthenticated, error: _parseError(e));
    }
  }

  Future<void> signOut() async {
    try {
      final googleSignIn = GoogleSignIn();
      await googleSignIn.signOut();
    } catch (_) {}
    try {
      await Supabase.instance.client.auth.signOut();
    } catch (_) {}
    await _storage.delete(key: _tokenKey);
    await _storage.delete(key: _emailKey);
    await _storage.delete(key: _nameKey);
    _api.clearAuthToken();
    state = const AuthState(status: AuthStatus.unauthenticated);
  }

  Future<void> resetPassword(String email) async {
    try {
      await _api.resetPassword(email);
    } catch (e) {
      state = state.copyWith(error: _parseError(e));
    }
  }

  Future<void> _saveSession(String token, String email, String? name) async {
    _api.setAuthToken(token);
    await _storage.write(key: _tokenKey, value: token);
    await _storage.write(key: _emailKey, value: email);
    if (name != null) await _storage.write(key: _nameKey, value: name);
  }

  String _parseError(dynamic e) {
    final msg = e.toString();
    if (msg.contains('Already Registered') || msg.contains('already registered')) {
      return 'Email already registered';
    }
    if (msg.contains('Invalid login credentials')) {
      return 'Invalid email or password';
    }
    if (msg.contains('Connection refused') || msg.contains('SocketException') || msg.contains('timeout')) {
      return 'Cannot reach server. Make sure you are on the same WiFi network and the backend is running.';
    }
    return msg.replaceAll('Exception: ', '');
  }

  void clearError() {
    state = state.copyWith(clearError: true);
  }
}

final authProvider = StateNotifierProvider<AuthNotifier, AuthState>((ref) {
  final api = ref.watch(apiServiceProvider);
  return AuthNotifier(api);
});
