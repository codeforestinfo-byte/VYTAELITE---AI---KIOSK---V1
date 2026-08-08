class UserProfile {
  final String id;
  final String email;
  final String? fullName;
  final bool isActive;
  final bool hasProfile;
  final bool hasPin;

  const UserProfile({
    required this.id,
    required this.email,
    this.fullName,
    this.isActive = true,
    this.hasProfile = false,
    this.hasPin = false,
  });

  factory UserProfile.fromJson(Map<String, dynamic> json) {
    return UserProfile(
      id: json['id'] as String,
      email: json['email'] as String,
      fullName: json['full_name'] as String?,
      isActive: json['is_active'] as bool? ?? true,
      hasProfile: json['has_profile'] as bool? ?? false,
      hasPin: json['has_pin'] as bool? ?? false,
    );
  }
}
