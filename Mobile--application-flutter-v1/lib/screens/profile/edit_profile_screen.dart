import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import '../../providers/profile_provider.dart';
import '../../providers/auth_provider.dart';

class EditProfileScreen extends ConsumerStatefulWidget {
  const EditProfileScreen({super.key});

  @override
  ConsumerState<EditProfileScreen> createState() => _EditProfileScreenState();
}

class _EditProfileScreenState extends ConsumerState<EditProfileScreen> {
  @override
  void initState() {
    super.initState();
    Future.microtask(() => ref.read(profileProvider.notifier).loadProfile());
  }

  @override
  Widget build(BuildContext context) {
    final profileState = ref.watch(profileProvider);
    final authState = ref.watch(authProvider);
    final profile = profileState.profile;
    final user = authState.user;
    final name = user?.fullName ?? '';

    return Scaffold(
      appBar: AppBar(title: const Text('Edit Profile')),
      body: profileState.isLoading
          ? const Center(child: CircularProgressIndicator())
          : SingleChildScrollView(
              padding: const EdgeInsets.all(16),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  Center(
                    child: CircleAvatar(
                      radius: 48,
                      backgroundColor: Theme.of(context).colorScheme.primaryContainer,
                      child: Text(
                        name.isNotEmpty ? name[0].toUpperCase() : 'U',
                        style: TextStyle(
                          fontSize: 36,
                          color: Theme.of(context).colorScheme.primary,
                          fontWeight: FontWeight.bold,
                        ),
                      ),
                    ),
                  ),
                  const SizedBox(height: 24),
                  _buildInfoCard('Name', name.isNotEmpty ? name : 'Not set'),
                  _buildInfoCard('Email', user?.email ?? 'Not set'),
                  if (profile != null) ...[
                    _buildInfoCard('Age', '${profile.age ?? "-"}'),
                    _buildInfoCard('Gender', (profile.gender ?? "-").replaceAll('-', ' ')),
                    _buildInfoCard('Height', '${profile.heightCm ?? "-"} cm'),
                    _buildInfoCard('Weight', '${profile.weightKg ?? "-"} kg'),
                    _buildInfoCard('Activity', (profile.activityLevel ?? "-").replaceAll('_', ' ')),
                    _buildInfoCard('Budget', '\$${(profile.monthlyBudget ?? 0).toStringAsFixed(0)}/month'),
                    _buildInfoCard('Goals', profile.goals.map((g) => g.name.replaceAll('_', ' ')).join(', ')),
                  ],
                  const SizedBox(height: 24),
                  ElevatedButton(
                    onPressed: () => context.push('/onboarding'),
                    child: const Text('Edit Wellness Profile'),
                  ),
                ],
              ),
            ),
    );
  }

  Widget _buildInfoCard(String label, String value) {
    return Card(
      margin: const EdgeInsets.only(bottom: 8),
      child: ListTile(
        title: Text(label, style: TextStyle(fontSize: 13, color: Colors.grey.shade600)),
        subtitle: Text(value, style: const TextStyle(fontSize: 16)),
      ),
    );
  }
}
