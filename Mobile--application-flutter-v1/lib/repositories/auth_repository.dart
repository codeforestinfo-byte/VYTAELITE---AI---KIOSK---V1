import '../services/api_service.dart';

class AuthRepository {
  final ApiService _api;

  AuthRepository(this._api);

  Future<Map<String, dynamic>> signUp(String email, String password, {String? fullName}) {
    return _api.signUp(email, password, fullName: fullName);
  }

  Future<Map<String, dynamic>> signIn(String email, String password) {
    return _api.signIn(email, password);
  }

  Future<void> resetPassword(String email) => _api.resetPassword(email);
}
