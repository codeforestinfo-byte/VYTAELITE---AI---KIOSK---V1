class GoalItem {
  final String name;
  final String priority;

  const GoalItem({required this.name, this.priority = 'medium'});

  factory GoalItem.fromJson(Map<String, dynamic> json) {
    return GoalItem(
      name: json['name'] as String? ?? '',
      priority: json['priority'] as String? ?? 'medium',
    );
  }

  Map<String, dynamic> toJson() => {'name': name, 'priority': priority};
}

class WellnessProfile {
  final int? age;
  final String? gender;
  final double? heightCm;
  final double? weightKg;
  final String? activityLevel;
  final double? monthlyBudget;
  final List<String> dietaryPreferences;
  final List<String> allergies;
  final List<String> sensitivities;
  final List<String> digestiveConcerns;
  final List<String> lifestyleFactors;
  final List<GoalItem> goals;

  const WellnessProfile({
    this.age,
    this.gender,
    this.heightCm,
    this.weightKg,
    this.activityLevel,
    this.monthlyBudget,
    this.dietaryPreferences = const [],
    this.allergies = const [],
    this.sensitivities = const [],
    this.digestiveConcerns = const [],
    this.lifestyleFactors = const [],
    this.goals = const [],
  });

  factory WellnessProfile.fromJson(Map<String, dynamic> json) {
    return WellnessProfile(
      age: json['age'] as int?,
      gender: json['gender'] as String?,
      heightCm: (json['height_cm'] as num?)?.toDouble(),
      weightKg: (json['weight_kg'] as num?)?.toDouble(),
      activityLevel: json['activity_level'] as String?,
      monthlyBudget: (json['monthly_budget'] as num?)?.toDouble(),
      dietaryPreferences: List<String>.from(json['dietary_preferences'] ?? []),
      allergies: List<String>.from(json['allergies'] ?? []),
      sensitivities: List<String>.from(json['sensitivities'] ?? []),
      digestiveConcerns: List<String>.from(json['digestive_concerns'] ?? []),
      lifestyleFactors: List<String>.from(json['lifestyle_factors'] ?? []),
      goals: (json['goals'] as List<dynamic>?)
              ?.map((g) => GoalItem.fromJson(g as Map<String, dynamic>))
              .toList() ??
          [],
    );
  }

  Map<String, dynamic> toJson() => {
        'age': age,
        'gender': gender,
        'height_cm': heightCm,
        'weight_kg': weightKg,
        'activity_level': activityLevel,
        'monthly_budget': monthlyBudget,
        'dietary_preferences': dietaryPreferences,
        'allergies': allergies,
        'sensitivities': sensitivities,
        'digestive_concerns': digestiveConcerns,
        'lifestyle_factors': lifestyleFactors,
        'goals': goals.map((g) => g.toJson()).toList(),
      };

  WellnessProfile copyWith({
    int? age,
    String? gender,
    double? heightCm,
    double? weightKg,
    String? activityLevel,
    double? monthlyBudget,
    List<String>? dietaryPreferences,
    List<String>? allergies,
    List<String>? sensitivities,
    List<String>? digestiveConcerns,
    List<String>? lifestyleFactors,
    List<GoalItem>? goals,
  }) {
    return WellnessProfile(
      age: age ?? this.age,
      gender: gender ?? this.gender,
      heightCm: heightCm ?? this.heightCm,
      weightKg: weightKg ?? this.weightKg,
      activityLevel: activityLevel ?? this.activityLevel,
      monthlyBudget: monthlyBudget ?? this.monthlyBudget,
      dietaryPreferences: dietaryPreferences ?? this.dietaryPreferences,
      allergies: allergies ?? this.allergies,
      sensitivities: sensitivities ?? this.sensitivities,
      digestiveConcerns: digestiveConcerns ?? this.digestiveConcerns,
      lifestyleFactors: lifestyleFactors ?? this.lifestyleFactors,
      goals: goals ?? this.goals,
    );
  }

  bool get isComplete =>
      age != null &&
      gender != null &&
      heightCm != null &&
      weightKg != null &&
      activityLevel != null &&
      goals.isNotEmpty;
}
