import 'package:flutter/material.dart';
import '../../../models/wellness_profile.dart';
import '../../../utils/constants.dart';
import '../../../widgets/assessment_step_card.dart';

class LifestyleScreen extends StatefulWidget {
  final WellnessProfile profile;
  final ValueChanged<WellnessProfile> onUpdate;
  final VoidCallback onNext;
  final VoidCallback onBack;

  const LifestyleScreen({
    super.key,
    required this.profile,
    required this.onUpdate,
    required this.onNext,
    required this.onBack,
  });

  @override
  State<LifestyleScreen> createState() => _LifestyleScreenState();
}

class _LifestyleScreenState extends State<LifestyleScreen> {
  late List<String> _selected;

  @override
  void initState() {
    super.initState();
    _selected = List.from(widget.profile.lifestyleFactors);
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Lifestyle')),
      body: SingleChildScrollView(
        child: AssessmentStepCard(
          title: 'Your lifestyle',
          subtitle: 'Select factors that describe your daily life',
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Wrap(
                spacing: 8,
                runSpacing: 8,
                children: AppConstants.lifestyleOptions.map((factor) {
                  final selected = _selected.contains(factor);
                  return FilterChip(
                    label: Text(factor.replaceAll('_', ' ').toUpperCase()),
                    selected: selected,
                    onSelected: (val) {
                      setState(() {
                        if (val) {
                          _selected.add(factor);
                        } else {
                          _selected.remove(factor);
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
                        widget.onUpdate(widget.profile.copyWith(lifestyleFactors: _selected));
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
