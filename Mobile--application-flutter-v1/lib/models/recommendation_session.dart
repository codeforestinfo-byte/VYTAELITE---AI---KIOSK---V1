import 'recommendation.dart';

class RecommendationSession {
  final String id;
  final List<Recommendation> recommendations;
  final String? profileSummary;
  final DateTime createdAt;

  const RecommendationSession({
    required this.id,
    required this.recommendations,
    this.profileSummary,
    required this.createdAt,
  });

  factory RecommendationSession.fromJson(Map<String, dynamic> json) {
    return RecommendationSession(
      id: json['id'] as String,
      recommendations: (json['recommendations'] as List<dynamic>)
          .map((r) => Recommendation.fromJson(r as Map<String, dynamic>))
          .toList(),
      profileSummary: json['profile_summary'] as String?,
      createdAt: DateTime.parse(json['created_at'] as String),
    );
  }
}
