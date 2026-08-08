import '../models/recommendation_session.dart';
import '../services/api_service.dart';

class RecommendationsRepository {
  final ApiService _api;

  RecommendationsRepository(this._api);

  Future<Map<String, dynamic>> generate() => _api.generateRecommendations();

  Future<List<RecommendationSession>> getHistory() => _api.getHistory();

  Future<RecommendationSession> getSessionDetail(String sessionId) =>
      _api.getSessionDetail(sessionId);
}
