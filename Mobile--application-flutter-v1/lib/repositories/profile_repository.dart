import '../models/wellness_profile.dart';
import '../services/api_service.dart';

class ProfileRepository {
  final ApiService _api;

  ProfileRepository(this._api);

  Future<WellnessProfile> getProfile() => _api.getProfile();

  Future<void> saveProfile(WellnessProfile profile) => _api.saveProfile(profile);
}
