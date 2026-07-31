import 'package:flutter/material.dart';
import '../../../models/wellness_profile.dart';
import '../../../utils/constants.dart';
import '../../../widgets/assessment_step_card.dart';

class BasicInfoScreen extends StatefulWidget {
  final WellnessProfile profile;
  final ValueChanged<WellnessProfile> onUpdate;
  final VoidCallback onNext;

  const BasicInfoScreen({
    super.key,
    required this.profile,
    required this.onUpdate,
    required this.onNext,
  });

  @override
  State<BasicInfoScreen> createState() => _BasicInfoScreenState();
}

class _BasicInfoScreenState extends State<BasicInfoScreen> {
  late TextEditingController _ageController;
  late TextEditingController _heightController;
  late TextEditingController _weightController;
  String? _gender;
  String? _activityLevel;

  @override
  void initState() {
    super.initState();
    _ageController = TextEditingController(text: widget.profile.age?.toString() ?? '');
    _heightController = TextEditingController(text: widget.profile.heightCm?.toString() ?? '');
    _weightController = TextEditingController(text: widget.profile.weightKg?.toString() ?? '');
    _gender = widget.profile.gender;
    _activityLevel = widget.profile.activityLevel;
  }

  @override
  void dispose() {
    _ageController.dispose();
    _heightController.dispose();
    _weightController.dispose();
    super.dispose();
  }

  void _submit() {
    final updated = widget.profile.copyWith(
      age: int.tryParse(_ageController.text),
      gender: _gender,
      heightCm: double.tryParse(_heightController.text),
      weightKg: double.tryParse(_weightController.text),
      activityLevel: _activityLevel,
    );
    widget.onUpdate(updated);
    widget.onNext();
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Basic Info')),
      body: SingleChildScrollView(
        child: AssessmentStepCard(
          title: 'Tell us about yourself',
          subtitle: 'This helps us personalize your recommendations',
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              TextField(
                controller: _ageController,
                keyboardType: TextInputType.number,
                decoration: const InputDecoration(labelText: 'Age'),
              ),
              const SizedBox(height: 16),
              DropdownButtonFormField<String>(
                value: _gender,
                decoration: const InputDecoration(labelText: 'Gender'),
                items: AppConstants.genderOptions
                    .map((g) => DropdownMenuItem(value: g, child: Text(g.replaceAll('-', ' ').replaceAll('_', ' '))))
                    .toList(),
                onChanged: (v) => setState(() => _gender = v),
              ),
              const SizedBox(height: 16),
              TextField(
                controller: _heightController,
                keyboardType: TextInputType.number,
                decoration: const InputDecoration(labelText: 'Height (cm)'),
              ),
              const SizedBox(height: 16),
              TextField(
                controller: _weightController,
                keyboardType: TextInputType.number,
                decoration: const InputDecoration(labelText: 'Weight (kg)'),
              ),
              const SizedBox(height: 20),
              Text('Activity Level', style: Theme.of(context).textTheme.titleMedium),
              const SizedBox(height: 8),
              Wrap(
                spacing: 8,
                runSpacing: 8,
                children: AppConstants.activityLevels.map((level) {
                  final selected = _activityLevel == level;
                  return ChoiceChip(
                    label: Text(level.replaceAll('_', ' ').toUpperCase()),
                    selected: selected,
                    onSelected: (_) => setState(() => _activityLevel = level),
                  );
                }).toList(),
              ),
              const SizedBox(height: 24),
              ElevatedButton(onPressed: _submit, child: const Text('Next')),
            ],
          ),
        ),
      ),
    );
  }
}
