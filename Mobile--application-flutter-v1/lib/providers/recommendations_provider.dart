import 'package:flutter_riverpod/flutter_riverpod.dart';
import '../models/recommendation_session.dart';
import '../repositories/recommendations_repository.dart';
import '../services/api_service.dart';
import 'api_provider.dart';

final recommendationsRepositoryProvider = Provider<RecommendationsRepository>((ref) {
  final api = ref.watch(apiServiceProvider);
  return RecommendationsRepository(api);
});

class RecommendationsState {
  final List<RecommendationSession> history;
  final RecommendationSession? selectedSession;
  final bool isLoadingHistory;
  final bool isLoadingDetail;
  final bool isGenerating;
  final String? error;

  const RecommendationsState({
    this.history = const [],
    this.selectedSession,
    this.isLoadingHistory = false,
    this.isLoadingDetail = false,
    this.isGenerating = false,
    this.error,
  });

  RecommendationsState copyWith({
    List<RecommendationSession>? history,
    RecommendationSession? selectedSession,
    bool? isLoadingHistory,
    bool? isLoadingDetail,
    bool? isGenerating,
    String? error,
    bool clearError = false,
    bool clearSession = false,
  }) {
    return RecommendationsState(
      history: history ?? this.history,
      selectedSession: clearSession ? null : (selectedSession ?? this.selectedSession),
      isLoadingHistory: isLoadingHistory ?? this.isLoadingHistory,
      isLoadingDetail: isLoadingDetail ?? this.isLoadingDetail,
      isGenerating: isGenerating ?? this.isGenerating,
      error: clearError ? null : (error ?? this.error),
    );
  }
}

class RecommendationsNotifier extends StateNotifier<RecommendationsState> {
  final RecommendationsRepository _repo;

  RecommendationsNotifier(this._repo) : super(const RecommendationsState());

  Future<void> loadHistory() async {
    state = state.copyWith(isLoadingHistory: true, clearError: true);
    try {
      final history = await _repo.getHistory();
      state = state.copyWith(history: history, isLoadingHistory: false);
    } catch (e) {
      state = state.copyWith(isLoadingHistory: false, error: e.toString());
    }
  }

  Future<void> loadSessionDetail(String sessionId) async {
    state = state.copyWith(isLoadingDetail: true, clearError: true);
    try {
      final session = await _repo.getSessionDetail(sessionId);
      state = state.copyWith(selectedSession: session, isLoadingDetail: false);
    } catch (e) {
      state = state.copyWith(isLoadingDetail: false, error: e.toString());
    }
  }

  Future<void> generate() async {
    state = state.copyWith(isGenerating: true, clearError: true);
    try {
      await _repo.generate();
      await loadHistory();
      state = state.copyWith(isGenerating: false);
    } catch (e) {
      state = state.copyWith(isGenerating: false, error: e.toString());
    }
  }
}

final recommendationsProvider = StateNotifierProvider<RecommendationsNotifier, RecommendationsState>((ref) {
  final repo = ref.watch(recommendationsRepositoryProvider);
  return RecommendationsNotifier(repo);
});
