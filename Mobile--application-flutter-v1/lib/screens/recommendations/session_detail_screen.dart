import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:intl/intl.dart';
import '../../providers/recommendations_provider.dart';
import '../../widgets/product_card.dart';
import '../../widgets/loading_overlay.dart';

class SessionDetailScreen extends ConsumerStatefulWidget {
  final String sessionId;

  const SessionDetailScreen({super.key, required this.sessionId});

  @override
  ConsumerState<SessionDetailScreen> createState() => _SessionDetailScreenState();
}

class _SessionDetailScreenState extends ConsumerState<SessionDetailScreen> {
  @override
  void initState() {
    super.initState();
    Future.microtask(() => ref.read(recommendationsProvider.notifier).loadSessionDetail(widget.sessionId));
  }

  @override
  Widget build(BuildContext context) {
    final state = ref.watch(recommendationsProvider);
    final session = state.selectedSession;

    return Scaffold(
      appBar: AppBar(title: const Text('Session Details')),
      body: LoadingOverlay(
        isLoading: state.isLoadingDetail,
        child: session == null
            ? const Center(child: Text('Session not found'))
            : SingleChildScrollView(
                padding: const EdgeInsets.all(16),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Card(
                      child: Padding(
                        padding: const EdgeInsets.all(16),
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Row(
                              children: [
                                Icon(Icons.calendar_today, size: 16, color: Colors.grey.shade600),
                                const SizedBox(width: 8),
                                Text(
                                  DateFormat('MMMM d, yyyy • h:mm a').format(session.createdAt),
                                  style: TextStyle(color: Colors.grey.shade600),
                                ),
                              ],
                            ),
                            if (session.profileSummary != null) ...[
                              const SizedBox(height: 8),
                              Row(
                                children: [
                                  Icon(Icons.person_outline, size: 16, color: Colors.grey.shade600),
                                  const SizedBox(width: 8),
                                  Expanded(
                                    child: Text(
                                      session.profileSummary!,
                                      style: TextStyle(color: Colors.grey.shade600),
                                    ),
                                  ),
                                ],
                              ),
                            ],
                            const SizedBox(height: 8),
                            Text(
                              '${session.recommendations.length} products recommended',
                              style: const TextStyle(fontWeight: FontWeight.w600),
                            ),
                          ],
                        ),
                      ),
                    ),
                    const SizedBox(height: 16),
                    Text(
                      'Recommended Products',
                      style: Theme.of(context).textTheme.titleMedium?.copyWith(fontWeight: FontWeight.bold),
                    ),
                    const SizedBox(height: 8),
                    ...session.recommendations.asMap().entries.map((entry) {
                      final rec = entry.value;
                      return ProductCard(recommendation: rec);
                    }),
                  ],
                ),
              ),
      ),
    );
  }
}
