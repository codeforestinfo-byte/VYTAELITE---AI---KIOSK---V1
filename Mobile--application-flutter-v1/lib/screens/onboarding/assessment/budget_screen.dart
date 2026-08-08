import 'package:flutter/material.dart';
import '../../../models/wellness_profile.dart';
import '../../../utils/constants.dart';
import '../../../widgets/assessment_step_card.dart';

class BudgetScreen extends StatefulWidget {
  final WellnessProfile profile;
  final ValueChanged<WellnessProfile> onUpdate;
  final VoidCallback onNext;
  final VoidCallback onBack;

  const BudgetScreen({
    super.key,
    required this.profile,
    required this.onUpdate,
    required this.onNext,
    required this.onBack,
  });

  @override
  State<BudgetScreen> createState() => _BudgetScreenState();
}

class _BudgetScreenState extends State<BudgetScreen> {
  late double _budget;

  @override
  void initState() {
    super.initState();
    _budget = widget.profile.monthlyBudget ?? 50;
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Budget')),
      body: SingleChildScrollView(
        child: AssessmentStepCard(
          title: 'Monthly supplement budget',
          subtitle: 'How much do you want to spend per month?',
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Text(
                '\$${_budget.toStringAsFixed(0)}',
                style: Theme.of(context).textTheme.headlineLarge?.copyWith(
                      fontWeight: FontWeight.bold,
                      color: Theme.of(context).colorScheme.primary,
                    ),
                textAlign: TextAlign.center,
              ),
              const SizedBox(height: 16),
              Slider(
                value: _budget,
                min: AppConstants.minBudget,
                max: AppConstants.maxBudget,
                divisions: 58,
                label: '\$${_budget.toStringAsFixed(0)}',
                onChanged: (v) => setState(() => _budget = v),
              ),
              Row(
                mainAxisAlignment: MainAxisAlignment.spaceBetween,
                children: [
                  Text('\$${AppConstants.minBudget.toInt()}', style: TextStyle(color: Colors.grey.shade600)),
                  Text('\$${AppConstants.maxBudget.toInt()}', style: TextStyle(color: Colors.grey.shade600)),
                ],
              ),
              const SizedBox(height: 16),
              Wrap(
                spacing: 8,
                runSpacing: 8,
                children: AppConstants.budgetPresets.map((amount) {
                  final selected = _budget == amount;
                  return ChoiceChip(
                    label: Text('\$${amount.toInt()}'),
                    selected: selected,
                    onSelected: (_) => setState(() => _budget = amount),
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
                        widget.onUpdate(widget.profile.copyWith(monthlyBudget: _budget));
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
