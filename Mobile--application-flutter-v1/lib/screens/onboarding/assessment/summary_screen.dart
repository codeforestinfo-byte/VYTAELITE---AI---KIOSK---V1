import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import '../../../models/wellness_profile.dart';
import '../../../providers/profile_provider.dart';
import '../../../widgets/loading_overlay.dart';

class SummaryScreen extends ConsumerStatefulWidget {
  final WellnessProfile profile;
  final VoidCallback onBack;

  const SummaryScreen({super.key, required this.profile, required this.onBack});

  @override
  ConsumerState<SummaryScreen> createState() => _SummaryScreenState();
}

class _SummaryScreenState extends ConsumerState<SummaryScreen> {
  @override
  Widget build(BuildContext context) {
    final profileState = ref.watch(profileProvider);

    return Scaffold(
      appBar: AppBar(title: const Text('Review Profile')),
      body: LoadingOverlay(
        isLoading: profileState.isSaving,
        child: SingleChildScrollView(
          padding: const EdgeInsets.all(16),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              _buildSection('Basic Info', [
                'Age: ${widget.profile.age ?? "-"}',
                'Gender: ${widget.profile.gender ?? "-"}',
                'Height: ${widget.profile.heightCm ?? "-"} cm',
                'Weight: ${widget.profile.weightKg ?? "-"} kg',
                'Activity: ${widget.profile.activityLevel?.replaceAll("_", " ") ?? "-"}',
              ]),
              _buildSection('Dietary Preferences', widget.profile.dietaryPreferences.isEmpty
                  ? ['None selected']
                  : widget.profile.dietaryPreferences.map((d) => d.replaceAll('_', ' ')).toList()),
              _buildSection('Allergies', widget.profile.allergies.isEmpty
                  ? ['None selected']
                  : widget.profile.allergies.map((a) => a.replaceAll('_', ' ')).toList()),
              _buildSection('Sensitivities', widget.profile.sensitivities.isEmpty
                  ? ['None selected']
                  : widget.profile.sensitivities.map((s) => s.replaceAll('_', ' ')).toList()),
              _buildSection('Digestive Concerns', widget.profile.digestiveConcerns.isEmpty
                  ? ['None selected']
                  : widget.profile.digestiveConcerns.map((d) => d.replaceAll('_', ' ')).toList()),
              _buildSection('Lifestyle', widget.profile.lifestyleFactors.isEmpty
                  ? ['None selected']
                  : widget.profile.lifestyleFactors.map((l) => l.replaceAll('_', ' ')).toList()),
              _buildSection('Goals', widget.profile.goals.isEmpty
                  ? ['None selected']
                  : widget.profile.goals.map((g) => '${g.name.replaceAll('_', ' ')} (${g.priority})').toList()),
              _buildSection('Budget', ['\$${(widget.profile.monthlyBudget ?? 0).toStringAsFixed(0)}/month']),
              const SizedBox(height: 24),
              Row(
                children: [
                  Expanded(child: OutlinedButton(onPressed: widget.onBack, child: const Text('Back'))),
                  const SizedBox(width: 12),
                  Expanded(
                    child: ElevatedButton(
                      onPressed: _submit,
                      child: const Text('Submit Profile'),
                    ),
                  ),
                ],
              ),
              const SizedBox(height: 24),
            ],
          ),
        ),
      ),
    );
  }

  Widget _buildSection(String title, List<String> items) {
    return Card(
      margin: const EdgeInsets.only(bottom: 12),
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(title, style: const TextStyle(fontWeight: FontWeight.bold, fontSize: 16)),
            const SizedBox(height: 8),
            ...items.map((item) => Padding(
                  padding: const EdgeInsets.only(bottom: 4),
                  child: Text('• ${item[0].toUpperCase()}${item.substring(1)}'),
                )),
          ],
        ),
      ),
    );
  }

  Future<void> _submit() async {
    final success = await ref.read(profileProvider.notifier).saveProfile(widget.profile);
    if (!mounted) return;
    if (success) {
      context.go('/home');
    } else {
      final error = ref.read(profileProvider).error;
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text(error ?? 'Failed to save profile'), backgroundColor: Colors.red),
      );
    }
  }
}
