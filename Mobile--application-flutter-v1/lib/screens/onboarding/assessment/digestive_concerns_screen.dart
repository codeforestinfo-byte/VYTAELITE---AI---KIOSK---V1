import 'package:flutter/material.dart';
import '../../../models/wellness_profile.dart';
import '../../../utils/constants.dart';
import '../../../widgets/assessment_step_card.dart';

class DigestiveConcernsScreen extends StatefulWidget {
  final WellnessProfile profile;
  final ValueChanged<WellnessProfile> onUpdate;
  final VoidCallback onNext;
  final VoidCallback onBack;

  const DigestiveConcernsScreen({
    super.key,
    required this.profile,
    required this.onUpdate,
    required this.onNext,
    required this.onBack,
  });

  @override
  State<DigestiveConcernsScreen> createState() => _DigestiveConcernsScreenState();
}

class _DigestiveConcernsScreenState extends State<DigestiveConcernsScreen> {
  late List<String> _selected;

  @override
  void initState() {
    super.initState();
    _selected = List.from(widget.profile.digestiveConcerns);
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Digestive Concerns')),
      body: SingleChildScrollView(
        child: AssessmentStepCard(
          title: 'Digestive concerns',
          subtitle: 'Select any that apply to you',
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Wrap(
                spacing: 8,
                runSpacing: 8,
                children: AppConstants.digestiveConcernOptions.map((concern) {
                  final selected = _selected.contains(concern);
                  return FilterChip(
                    label: Text(concern.replaceAll('_', ' ').toUpperCase()),
                    selected: selected,
                    onSelected: (val) {
                      setState(() {
                        if (val) {
                          _selected.add(concern);
                        } else {
                          _selected.remove(concern);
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
                        widget.onUpdate(widget.profile.copyWith(digestiveConcerns: _selected));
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
