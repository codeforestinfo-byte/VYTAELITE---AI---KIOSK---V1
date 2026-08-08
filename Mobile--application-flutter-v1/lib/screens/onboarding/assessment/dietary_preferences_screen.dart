import 'package:flutter/material.dart';
import '../../../models/wellness_profile.dart';
import '../../../utils/constants.dart';
import '../../../widgets/assessment_step_card.dart';

class DietaryPreferencesScreen extends StatefulWidget {
  final WellnessProfile profile;
  final ValueChanged<WellnessProfile> onUpdate;
  final VoidCallback onNext;
  final VoidCallback onBack;

  const DietaryPreferencesScreen({
    super.key,
    required this.profile,
    required this.onUpdate,
    required this.onNext,
    required this.onBack,
  });

  @override
  State<DietaryPreferencesScreen> createState() => _DietaryPreferencesScreenState();
}

class _DietaryPreferencesScreenState extends State<DietaryPreferencesScreen> {
  late List<String> _selected;

  @override
  void initState() {
    super.initState();
    _selected = List.from(widget.profile.dietaryPreferences);
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Dietary Preferences')),
      body: SingleChildScrollView(
        child: AssessmentStepCard(
          title: 'Any dietary preferences?',
          subtitle: 'Select all that apply',
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Wrap(
                spacing: 8,
                runSpacing: 8,
                children: AppConstants.dietaryOptions.map((pref) {
                  final selected = _selected.contains(pref);
                  return FilterChip(
                    label: Text(pref.replaceAll('_', ' ').toUpperCase()),
                    selected: selected,
                    onSelected: (val) {
                      setState(() {
                        if (val) {
                          _selected.add(pref);
                        } else {
                          _selected.remove(pref);
                        }
                      });
                    },
                  );
                }).toList(),
              ),
              const SizedBox(height: 24),
              Row(
                children: [
                  Expanded(child: OutlinedButton(onPressed: widget.onBack, child: const Text('Back'))),
                  const SizedBox(width: 12),
                  Expanded(
                    child: ElevatedButton(
                      onPressed: () {
                        widget.onUpdate(widget.profile.copyWith(dietaryPreferences: _selected));
                        widget.onNext();
                      },
                      child: const Text('Next'),
                    ),
                  ),
                ],
              ),
            ],
          ),
        ),
      ),
    );
  }
}
