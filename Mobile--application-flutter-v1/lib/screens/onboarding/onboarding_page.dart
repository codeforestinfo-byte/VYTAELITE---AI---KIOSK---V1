import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import '../../models/wellness_profile.dart';
import '../../providers/profile_provider.dart';
import 'assessment/basic_info_screen.dart';
import 'assessment/dietary_preferences_screen.dart';
import 'assessment/allergies_screen.dart';
import 'assessment/digestive_concerns_screen.dart';
import 'assessment/lifestyle_screen.dart';
import 'assessment/goals_screen.dart';
import 'assessment/budget_screen.dart';
import 'assessment/summary_screen.dart';

class OnboardingPage extends ConsumerStatefulWidget {
  const OnboardingPage({super.key});

  @override
  ConsumerState<OnboardingPage> createState() => _OnboardingPageState();
}

class _OnboardingPageState extends ConsumerState<OnboardingPage> {
  int _currentStep = 0;
  WellnessProfile _profile = const WellnessProfile();

  void _nextStep() => setState(() => _currentStep++);
  void _prevStep() => setState(() => _currentStep--);
  void _updateProfile(WellnessProfile updated) => setState(() => _profile = updated);

  Widget _buildStep() {
    switch (_currentStep) {
      case 0:
        return BasicInfoScreen(
          profile: _profile,
          onUpdate: _updateProfile,
          onNext: _nextStep,
        );
      case 1:
        return DietaryPreferencesScreen(
          profile: _profile,
          onUpdate: _updateProfile,
          onNext: _nextStep,
          onBack: _prevStep,
        );
      case 2:
        return AllergiesScreen(
          profile: _profile,
          onUpdate: _updateProfile,
          onNext: _nextStep,
          onBack: _prevStep,
        );
      case 3:
        return DigestiveConcernsScreen(
          profile: _profile,
          onUpdate: _updateProfile,
          onNext: _nextStep,
          onBack: _prevStep,
        );
      case 4:
        return LifestyleScreen(
          profile: _profile,
          onUpdate: _updateProfile,
          onNext: _nextStep,
          onBack: _prevStep,
        );
      case 5:
        return GoalsScreen(
          profile: _profile,
          onUpdate: _updateProfile,
          onNext: _nextStep,
          onBack: _prevStep,
        );
      case 6:
        return BudgetScreen(
          profile: _profile,
          onUpdate: _updateProfile,
          onNext: _nextStep,
          onBack: _prevStep,
        );
      case 7:
        return SummaryScreen(
          profile: _profile,
          onBack: _prevStep,
        );
      default:
        return const SizedBox.shrink();
    }
  }

  @override
  Widget build(BuildContext context) {
    return _buildStep();
  }
}
