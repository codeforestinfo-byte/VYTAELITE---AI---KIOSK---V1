import 'dart:async';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import '../services/api_service.dart';
import 'api_provider.dart';

const _permanentTokenKey = 'permanent_qr_token';

class QrState {
  final String? token;
  final DateTime? expiresAt;
  final bool isLoading;
  final String? error;
  final bool isPermanent;
  final String? permanentToken;
  final DateTime? permanentCreatedAt;
  final int permanentScanCount;
  final DateTime? permanentLastScannedAt;
  final bool hasPermanent;

  const QrState({
    this.token,
    this.expiresAt,
    this.isLoading = false,
    this.error,
    this.isPermanent = false,
    this.permanentToken,
    this.permanentCreatedAt,
    this.permanentScanCount = 0,
    this.permanentLastScannedAt,
    this.hasPermanent = false,
  });

  QrState copyWith({
    String? token,
    DateTime? expiresAt,
    bool? isLoading,
    String? error,
    bool clearError = false,
    bool? isPermanent,
    String? permanentToken,
    DateTime? permanentCreatedAt,
    int? permanentScanCount,
    DateTime? permanentLastScannedAt,
    bool? hasPermanent,
  }) {
    return QrState(
      token: token ?? this.token,
      expiresAt: expiresAt ?? this.expiresAt,
      isLoading: isLoading ?? this.isLoading,
      error: clearError ? null : (error ?? this.error),
      isPermanent: isPermanent ?? this.isPermanent,
      permanentToken: permanentToken ?? this.permanentToken,
      permanentCreatedAt: permanentCreatedAt ?? this.permanentCreatedAt,
      permanentScanCount: permanentScanCount ?? this.permanentScanCount,
      permanentLastScannedAt: permanentLastScannedAt ?? this.permanentLastScannedAt,
      hasPermanent: hasPermanent ?? this.hasPermanent,
    );
  }

  int get secondsRemaining {
    if (expiresAt == null) return 0;
    final diff = expiresAt!.difference(DateTime.now()).inSeconds;
    return diff > 0 ? diff : 0;
  }

  bool get isExpired => secondsRemaining <= 0;

  String get displayToken => isPermanent ? (permanentToken ?? '') : (token ?? '');
}

class QrNotifier extends StateNotifier<QrState> {
  final ApiService _api;
  final FlutterSecureStorage _storage;
  Timer? _timer;

  QrNotifier(this._api) : _storage = const FlutterSecureStorage(), super(const QrState());

  Future<void> loadPermanentQr() async {
    try {
      final result = await _api.getMyQr();
      if (result['exists'] == true) {
        final cachedToken = await _storage.read(key: _permanentTokenKey);
        state = state.copyWith(
          hasPermanent: true,
          isPermanent: true,
          permanentToken: cachedToken ?? result['token'],
          permanentCreatedAt: result['created_at'] != null
              ? DateTime.parse(result['created_at'])
              : null,
          permanentScanCount: result['scan_count'] ?? 0,
          permanentLastScannedAt: result['last_scanned_at'] != null
              ? DateTime.parse(result['last_scanned_at'])
              : null,
        );
      } else {
        await _storage.delete(key: _permanentTokenKey);
        state = state.copyWith(
          hasPermanent: false,
          isPermanent: false,
          permanentToken: null,
        );
      }
    } catch (e) {
      // Silent fail on load
    }
  }

  Future<void> generatePermanentQr() async {
    state = state.copyWith(isLoading: true, clearError: true, isPermanent: true);
    try {
      final result = await _api.generatePermanentQr();
      final token = result['token'] as String;
      await _storage.write(key: _permanentTokenKey, value: token);
      state = state.copyWith(
        permanentToken: token,
        permanentCreatedAt: DateTime.parse(result['created_at']),
        hasPermanent: true,
        isLoading: false,
        permanentScanCount: 0,
        permanentLastScannedAt: null,
      );
    } catch (e) {
      state = state.copyWith(isLoading: false, error: e.toString());
    }
  }

  Future<void> revokePermanentQr() async {
    state = state.copyWith(isLoading: true, clearError: true);
    try {
      await _api.revokeQr();
      await _storage.delete(key: _permanentTokenKey);
      state = state.copyWith(
        hasPermanent: false,
        isPermanent: false,
        permanentToken: null,
        permanentCreatedAt: null,
        permanentScanCount: 0,
        permanentLastScannedAt: null,
        isLoading: false,
      );
    } catch (e) {
      state = state.copyWith(isLoading: false, error: e.toString());
    }
  }

  Future<void> generateQr() async {
    state = state.copyWith(isLoading: true, clearError: true, isPermanent: false);
    try {
      final result = await _api.generateQr();
      final expiresAt = DateTime.parse(result['expires_at']!);
      state = state.copyWith(
        token: result['token'],
        expiresAt: expiresAt,
        isLoading: false,
      );
      _startCountdown();
    } catch (e) {
      state = state.copyWith(isLoading: false, error: e.toString());
    }
  }

  void setMode({required bool permanent}) {
    _timer?.cancel();
    state = state.copyWith(isPermanent: permanent, clearError: true);
  }

  void _startCountdown() {
    _timer?.cancel();
    _timer = Timer.periodic(const Duration(seconds: 1), (_) {
      if (state.isExpired) {
        _timer?.cancel();
      }
      state = state.copyWith();
    });
  }

  @override
  void dispose() {
    _timer?.cancel();
    super.dispose();
  }
}

final qrProvider = StateNotifierProvider<QrNotifier, QrState>((ref) {
  final api = ref.watch(apiServiceProvider);
  return QrNotifier(api);
});
