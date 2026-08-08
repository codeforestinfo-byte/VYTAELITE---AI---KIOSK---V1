import 'package:flutter_riverpod/flutter_riverpod.dart';
import '../models/wellness_profile.dart';
import '../repositories/profile_repository.dart';
import '../services/api_service.dart';
import 'api_provider.dart';

final profileRepositoryProvider = Provider<ProfileRepository>((ref) {
  final api = ref.watch(apiServiceProvider);
  return ProfileRepository(api);
});

class ProfileState {
  final WellnessProfile? profile;
  final bool isLoading;
  final String? error;
  final bool isSaving;

  const ProfileState({
    this.profile,
    this.isLoading = false,
    this.error,
    this.isSaving = false,
  });

  ProfileState copyWith({
    WellnessProfile? profile,
    bool? isLoading,
    String? error,
    bool? isSaving,
    bool clearError = false,
    bool clearProfile = false,
  }) {
    return ProfileState(
      profile: clearProfile ? null : (profile ?? this.profile),
      isLoading: isLoading ?? this.isLoading,
      error: clearError ? null : (error ?? this.error),
      isSaving: isSaving ?? this.isSaving,
    );
  }

  bool get isComplete => profile?.isComplete ?? false;
}

class ProfileNotifier extends StateNotifier<ProfileState> {
  final ProfileRepository _repo;

  ProfileNotifier(this._repo) : super(const ProfileState());

  Future<void> loadProfile() async {
    state = state.copyWith(isLoading: true, clearError: true);
    try {
      final profile = await _repo.getProfile();
      state = state.copyWith(profile: profile, isLoading: false);
    } catch (e) {
      state = state.copyWith(isLoading: false, error: e.toString());
    }
  }

  Future<bool> saveProfile(WellnessProfile profile) async {
    state = state.copyWith(isSaving: true, clearError: true);
    try {
      await _repo.saveProfile(profile);
      state = state.copyWith(profile: profile, isSaving: false);
      return true;
    } catch (e) {
      state = state.copyWith(isSaving: false, error: e.toString());
      return false;
    }
  }

  void updateLocal(WellnessProfile profile) {
    state = state.copyWith(profile: profile);
  }
}

final profileProvider = StateNotifierProvider<ProfileNotifier, ProfileState>((ref) {
  final repo = ref.watch(profileRepositoryProvider);
  return ProfileNotifier(repo);
});
