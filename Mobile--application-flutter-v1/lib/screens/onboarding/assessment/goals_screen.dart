import 'package:flutter/material.dart';
import '../../../models/wellness_profile.dart';
import '../../../utils/constants.dart';
import '../../../widgets/assessment_step_card.dart';
import '../../../widgets/goal_priority_chip.dart';

class GoalsScreen extends StatefulWidget {
  final WellnessProfile profile;
  final ValueChanged<WellnessProfile> onUpdate;
  final VoidCallback onNext;
  final VoidCallback onBack;

  const GoalsScreen({
    super.key,
    required this.profile,
    required this.onUpdate,
    required this.onNext,
    required this.onBack,
  });

  @override
  State<GoalsScreen> createState() => _GoalsScreenState();
}

class _GoalsScreenState extends State<GoalsScreen> {
  late List<String> _selectedGoals;

  @override
  void initState() {
    super.initState();
    _selectedGoals = widget.profile.goals.map((g) => g.name).toList();
  }

  void _toggleGoal(String goal) {
    setState(() {
      if (_selectedGoals.contains(goal)) {
        _selectedGoals.remove(goal);
      } else {
        _selectedGoals.add(goal);
      }
    });
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Goals')),
      body: SingleChildScrollView(
        child: AssessmentStepCard(
          title: 'Your wellness goals',
          subtitle: 'Select your goals (tap to toggle)',
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Wrap(
                spacing: 8,
                runSpacing: 8,
                children: AppConstants.goalOptions.map((goal) {
                  final index = _selectedGoals.indexOf(goal);
                  final selected = index != -1;
                  return GoalPriorityChip(
                    label: goal,
                    selected: selected,
                    rank: selected ? index + 1 : null,
                    onTap: () => _toggleGoal(goal),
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
                        final goals = _selectedGoals
                            .map((name) => GoalItem(name: name, priority: 'medium'))
                            .toList();
                        widget.onUpdate(widget.profile.copyWith(goals: goals));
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
