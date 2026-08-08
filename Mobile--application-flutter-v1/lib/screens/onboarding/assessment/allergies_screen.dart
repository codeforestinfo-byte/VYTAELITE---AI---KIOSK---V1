import 'package:flutter/material.dart';
import '../../../models/wellness_profile.dart';
import '../../../utils/constants.dart';
import '../../../widgets/assessment_step_card.dart';

class AllergiesScreen extends StatefulWidget {
  final WellnessProfile profile;
  final ValueChanged<WellnessProfile> onUpdate;
  final VoidCallback onNext;
  final VoidCallback onBack;

  const AllergiesScreen({
    super.key,
    required this.profile,
    required this.onUpdate,
    required this.onNext,
    required this.onBack,
  });

  @override
  State<AllergiesScreen> createState() => _AllergiesScreenState();
}

class _AllergiesScreenState extends State<AllergiesScreen> {
  late List<String> _selectedAllergies;
  late List<String> _selectedSensitivities;

  @override
  void initState() {
    super.initState();
    _selectedAllergies = List.from(widget.profile.allergies);
    _selectedSensitivities = List.from(widget.profile.sensitivities);
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Allergies & Sensitivities')),
      body: SingleChildScrollView(
        child: AssessmentStepCard(
          title: 'Allergies & Sensitivities',
          subtitle: 'Help us avoid products that may cause reactions',
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Text('Allergies', style: Theme.of(context).textTheme.titleMedium),
              const SizedBox(height: 8),
              Wrap(
                spacing: 8,
                runSpacing: 8,
                children: AppConstants.allergyOptions.map((allergy) {
                  final selected = _selectedAllergies.contains(allergy);
                  return FilterChip(
                    label: Text(allergy.toUpperCase()),
                    selected: selected,
                    onSelected: (val) {
                      setState(() {
                        if (val) {
                          _selectedAllergies.add(allergy);
                        } else {
                          _selectedAllergies.remove(allergy);
                        }
                      });
                    },
                  );
                }).toList(),
              ),
              const SizedBox(height: 20),
              Text('Sensitivities', style: Theme.of(context).textTheme.titleMedium),
              const SizedBox(height: 8),
              Wrap(
                spacing: 8,
                runSpacing: 8,
                children: AppConstants.sensitivityOptions.map((sens) {
                  final selected = _selectedSensitivities.contains(sens);
                  return FilterChip(
                    label: Text(sens.replaceAll('_', ' ').toUpperCase()),
                    selected: selected,
                    onSelected: (val) {
                      setState(() {
                        if (val) {
                          _selectedSensitivities.add(sens);
                        } else {
                          _selectedSensitivities.remove(sens);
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
                        widget.onUpdate(widget.profile.copyWith(
                          allergies: _selectedAllergies,
                          sensitivities: _selectedSensitivities,
                        ));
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
