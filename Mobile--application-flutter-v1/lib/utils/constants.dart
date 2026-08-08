class AppConstants {
  static const String appName = 'VYTA';
  static const String appTagline = 'Your AI Wellness Companion';

  static const List<String> onboardingSlides = [
    'Get personalized supplement recommendations powered by AI.',
    'Visit any VYTA Kiosk and scan your QR code for instant access.',
    'Set a PIN for quick kiosk login without your phone.',
    'Track your wellness journey and recommendation history.',
  ];

  static const List<String> genderOptions = [
    'male',
    'female',
    'non-binary',
    'prefer-not-to-say',
  ];

  static const List<String> activityLevels = [
    'sedentary',
    'lightly_active',
    'moderately_active',
    'very_active',
    'extremely_active',
  ];

  static const List<String> dietaryOptions = [
    'halal',
    'vegan',
    'vegetarian',
    'gluten_free',
    'lactose_free',
  ];

  static const List<String> allergyOptions = [
    'milk',
    'soy',
    'nuts',
    'seafood',
    'gluten',
  ];

  static const List<String> sensitivityOptions = [
    'lactose_intolerance',
    'caffeine_sensitivity',
    'gluten_sensitivity',
    'artificial_sweetener_sensitivity',
  ];

  static const List<String> digestiveConcernOptions = [
    'sensitive_stomach',
    'acid_reflux',
    'ibs',
    'bloating_after_whey',
    'difficulty_digesting_dairy',
    'digestive_discomfort_from_pre_workouts',
  ];

  static const List<String> lifestyleOptions = [
    'office_worker',
    'student',
    'shift_worker',
    'athlete',
    'parent',
    'frequent_traveler',
  ];

  static const List<String> goalOptions = [
    'weight_loss',
    'muscle_gain',
    'recovery',
    'better_sleep',
    'energy',
    'immunity',
    'beauty_skin_health',
    'womens_wellness',
  ];

  static const double minBudget = 10;
  static const double maxBudget = 300;
  static const List<double> budgetPresets = [30, 50, 100, 150];
}
