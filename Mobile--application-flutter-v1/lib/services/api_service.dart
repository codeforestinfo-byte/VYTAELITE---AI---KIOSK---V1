import 'package:dio/dio.dart';
import '../config/env.dart';
import '../models/wellness_profile.dart';
import '../models/recommendation_session.dart';

class ApiService {
  late final Dio _dio;

  ApiService() {
    _dio = Dio(BaseOptions(
      baseUrl: Env.apiBaseUrl,
      connectTimeout: const Duration(seconds: 15),
      receiveTimeout: const Duration(seconds: 15),
      headers: {'Content-Type': 'application/json'},
    ));

    _dio.interceptors.add(InterceptorsWrapper(
      onError: (error, handler) {
        final data = error.response?.data;
        final message = (data is Map && data['detail'] != null)
            ? data['detail'].toString()
            : error.message ?? 'Request failed';
        handler.next(DioException(
          requestOptions: error.requestOptions,
          response: error.response,
          type: error.type,
          error: message,
          message: message,
        ));
      },
    ));
  }

  void setAuthToken(String token) {
    _dio.options.headers['Authorization'] = 'Bearer $token';
  }

  void clearAuthToken() {
    _dio.options.headers.remove('Authorization');
  }

  // --- Auth ---

  Future<Map<String, dynamic>> signUp(String email, String password, {String? fullName}) async {
    final response = await _dio.post('/auth/register', data: {
      'email': email,
      'password': password,
      if (fullName != null) 'full_name': fullName,
    });
    return response.data as Map<String, dynamic>;
  }

  Future<Map<String, dynamic>> signIn(String email, String password) async {
    final response = await _dio.post('/auth/login', data: {
      'email': email,
      'password': password,
    });
    return response.data as Map<String, dynamic>;
  }

  Future<Map<String, dynamic>> signInWithGoogle(String idToken) async {
    final response = await _dio.post('/auth/google', data: {
      'id_token': idToken,
    });
    return response.data as Map<String, dynamic>;
  }

  Future<void> resetPassword(String email) async {
    await _dio.post('/auth/forgot-password', data: {'email': email});
  }

  Future<void> confirmPasswordReset(String token, String newPassword) async {
    await _dio.post('/auth/reset-password', data: {
      'token': token,
      'password': newPassword,
    });
  }

  Future<Map<String, dynamic>> verifyPhoneOTP(String idToken) async {
    final response = await _dio.post('/auth/verify-phone', data: {
      'id_token': idToken,
    });
    return response.data as Map<String, dynamic>;
  }

  Future<void> resetPasswordPhone(String resetToken, String newPassword) async {
    await _dio.post('/auth/reset-password-phone', data: {
      'reset_token': resetToken,
      'password': newPassword,
    });
  }

  Future<void> setPin(String pin) async {
    await _dio.post('/auth/set-pin', data: {'pin': pin});
  }

  Future<Map<String, String>> generateQr() async {
    final response = await _dio.post('/auth/generate-qr');
    return {
      'token': response.data['token'] as String,
      'expires_at': response.data['expires_at'] as String,
    };
  }

  Future<Map<String, dynamic>> generatePermanentQr() async {
    final response = await _dio.post('/auth/generate-permanent-qr');
    return response.data as Map<String, dynamic>;
  }

  Future<void> revokeQr() async {
    await _dio.post('/auth/revoke-qr');
  }

  Future<Map<String, dynamic>> getMyQr() async {
    final response = await _dio.get('/auth/my-qr');
    return response.data as Map<String, dynamic>;
  }

  Future<Map<String, dynamic>> verifyQr(String token) async {
    final response = await _dio.post('/auth/verify-qr', data: {'token': token});
    return response.data as Map<String, dynamic>;
  }

  Future<Map<String, dynamic>> loginPin(String email, String pin) async {
    final response = await _dio.post('/auth/login-pin', data: {
      'email': email,
      'pin': pin,
    });
    return response.data as Map<String, dynamic>;
  }

  Future<Map<String, dynamic>> getCurrentUser() async {
    final response = await _dio.get('/auth/me');
    return response.data as Map<String, dynamic>;
  }

  // --- Profile ---

  Future<WellnessProfile> getProfile() async {
    final response = await _dio.get('/profile');
    return WellnessProfile.fromJson(response.data);
  }

  Future<void> saveProfile(WellnessProfile profile) async {
    await _dio.put('/profile', data: profile.toJson());
  }

  // --- Recommendations ---

  Future<Map<String, dynamic>> generateRecommendations() async {
    final response = await _dio.post('/recommendations/generate');
    return response.data as Map<String, dynamic>;
  }

  Future<List<RecommendationSession>> getHistory() async {
    final response = await _dio.get('/recommendations/history');
    final data = response.data as List;
    return data
        .map((item) => RecommendationSession.fromJson(item as Map<String, dynamic>))
        .toList();
  }

  Future<RecommendationSession> getSessionDetail(String sessionId) async {
    final response = await _dio.get('/recommendations/history/$sessionId');
    return RecommendationSession.fromJson(response.data);
  }
}
