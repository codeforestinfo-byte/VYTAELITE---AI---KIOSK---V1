import 'package:flutter/material.dart';

class GoalPriorityChip extends StatelessWidget {
  final String label;
  final bool selected;
  final int? rank;
  final VoidCallback onTap;

  const GoalPriorityChip({
    super.key,
    required this.label,
    required this.selected,
    this.rank,
    required this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    return GestureDetector(
      onTap: onTap,
      child: AnimatedContainer(
        duration: const Duration(milliseconds: 200),
        padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 10),
        decoration: BoxDecoration(
          color: selected ? Theme.of(context).colorScheme.primary : Colors.grey.shade100,
          borderRadius: BorderRadius.circular(24),
          border: Border.all(
            color: selected
                ? Theme.of(context).colorScheme.primary
                : Colors.grey.shade300,
          ),
        ),
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            if (rank != null) ...[
              CircleAvatar(
                radius: 10,
                backgroundColor: Colors.white.withValues(alpha: 0.3),
                child: Text(
                  '$rank',
                  style: const TextStyle(fontSize: 11, fontWeight: FontWeight.bold),
                ),
              ),
              const SizedBox(width: 6),
            ],
            Text(
              label.replaceAll('_', ' ').toUpperCase(),
              style: TextStyle(
                color: selected ? Colors.white : Colors.grey.shade700,
                fontWeight: FontWeight.w600,
                fontSize: 12,
              ),
            ),
          ],
        ),
      ),
    );
  }
}
