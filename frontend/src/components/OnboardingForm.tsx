import { useState } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { useNavigate } from "react-router-dom";
import { api } from "../lib/api";
import { WellnessProfile } from "../lib/types";

const profileSchema = z.object({
  age: z.number().min(13).max(120).optional().nullable(),
  gender: z.string().optional().nullable(),
  height_cm: z.number().min(50).max(250).optional().nullable(),
  weight_kg: z.number().min(20).max(300).optional().nullable(),
  activity_level: z.string().optional().nullable(),
  monthly_budget: z.number().min(0).optional().nullable(),
  dietary_preferences: z.array(z.string()),
  allergies: z.array(z.string()),
  sensitivities: z.array(z.string()),
  digestive_concerns: z.array(z.string()),
  lifestyle_factors: z.array(z.string()),
  goals: z.array(z.object({ name: z.string(), priority: z.string() })),
});

type ProfileFormData = z.infer<typeof profileSchema>;

const STEPS = [
  "Basic Info",
  "Dietary Preferences",
  "Allergies & Sensitivities",
  "Digestive Concerns",
  "Lifestyle",
  "Goals",
  "Budget",
];

const DIETARY_OPTIONS = [
  "vegan", "vegetarian", "gluten_free", "dairy_free", "keto",
  "paleo", "halal", "kosher", "sugar_free", "soy_free",
];

const ALLERGY_OPTIONS = [
  "milk", "eggs", "fish", "shellfish", "tree_nuts",
  "peanuts", "wheat", "soy", "sesame",
];

const SENSITIVITY_OPTIONS = [
  "lactose_intolerance", "caffeine_sensitivity", "histamine",
  "fructose", "gluten_sensitivity",
];

const DIGESTIVE_OPTIONS = [
  "bloating_whey", "ibs", "acid_reflux", "constipation", "diarrhea",
];

const LIFESTYLE_OPTIONS = [
  "athlete", "desk_worker", "shift_worker", "student",
  "parent", "frequent_traveler", "stressed",
];

const GOAL_OPTIONS = [
  "muscle_gain", "weight_loss", "recovery", "energy",
  "endurance", "sleep", "stress_relief", "immunity",
  "gut_health", "overall_health", "focus", "hydration",
];

const ACTIVITY_LEVELS = [
  "sedentary", "lightly_active", "moderately_active", "very_active", "extremely_active",
];

const GENDER_OPTIONS = ["male", "female", "non_binary", "prefer_not_to_say"];

function ChipSelect({
  options,
  selected,
  onChange,
}: {
  options: string[];
  selected: string[];
  onChange: (val: string[]) => void;
}) {
  const toggle = (item: string) => {
    if (selected.includes(item)) {
      onChange(selected.filter((s) => s !== item));
    } else {
      onChange([...selected, item]);
    }
  };

  return (
    <div className="flex flex-wrap gap-2">
      {options.map((opt) => (
        <button
          key={opt}
          type="button"
          onClick={() => toggle(opt)}
          className={`px-3 py-1.5 rounded-full text-sm border transition-colors ${
            selected.includes(opt)
              ? "bg-blue-600 text-white border-blue-600"
              : "bg-white text-gray-700 border-gray-300 hover:border-blue-400"
          }`}
        >
          {opt.replace(/_/g, " ")}
        </button>
      ))}
    </div>
  );
}

function GoalChips({
  selected,
  onChange,
}: {
  selected: { name: string; priority: string }[];
  onChange: (val: { name: string; priority: string }[]) => void;
}) {
  const toggle = (item: string) => {
    const exists = selected.find((g) => g.name === item);
    if (exists) {
      onChange(selected.filter((g) => g.name !== item));
    } else {
      onChange([...selected, { name: item, priority: "medium" }]);
    }
  };

  return (
    <div className="flex flex-wrap gap-2">
      {GOAL_OPTIONS.map((opt) => {
        const isSelected = !!selected.find((g) => g.name === opt);
        return (
          <button
            key={opt}
            type="button"
            onClick={() => toggle(opt)}
            className={`px-3 py-1.5 rounded-full text-sm border transition-colors ${
              isSelected
                ? "bg-green-600 text-white border-green-600"
                : "bg-white text-gray-700 border-gray-300 hover:border-green-400"
            }`}
          >
            {opt.replace(/_/g, " ")}
          </button>
        );
      })}
    </div>
  );
}

export default function OnboardingForm() {
  const [step, setStep] = useState(0);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const navigate = useNavigate();

  const {
    register,
    handleSubmit,
    watch,
    setValue,
    formState: { errors },
  } = useForm<ProfileFormData>({
    resolver: zodResolver(profileSchema),
    defaultValues: {
      dietary_preferences: [],
      allergies: [],
      sensitivities: [],
      digestive_concerns: [],
      lifestyle_factors: [],
      goals: [],
    },
  });

  const formValues = watch();

  const onSubmit = async (data: ProfileFormData) => {
    setLoading(true);
    setError("");
    try {
      const profile: WellnessProfile = {
        ...data,
        goals: data.goals || [],
      };
      await api.profile.update(profile);
      navigate("/recommendations");
    } catch (err: any) {
      setError(err.message || "Failed to save profile");
    } finally {
      setLoading(false);
    }
  };

  const next = () => setStep((s) => Math.min(s + 1, STEPS.length - 1));
  const prev = () => setStep((s) => Math.max(s - 1, 0));

  return (
    <div className="max-w-2xl mx-auto">
      <div className="mb-6">
        <div className="flex items-center gap-2 mb-2">
          {STEPS.map((s, i) => (
            <div
              key={i}
              className={`h-2 flex-1 rounded-full ${
                i <= step ? "bg-blue-600" : "bg-gray-200"
              }`}
            />
          ))}
        </div>
        <p className="text-sm text-gray-500 text-center">
          Step {step + 1} of {STEPS.length}: {STEPS[step]}
        </p>
      </div>

      {error && (
        <div className="bg-red-50 text-red-600 p-3 rounded-lg mb-4 text-sm">
          {error}
        </div>
      )}

      <form onSubmit={handleSubmit(onSubmit)}>
        <div className="bg-white border border-gray-200 rounded-xl p-6 shadow-sm">
          {step === 0 && (
            <div className="space-y-4">
              <h3 className="text-lg font-semibold">Basic Information</h3>
              <div className="grid grid-cols-2 gap-4">
                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-1">Age</label>
                  <input
                    type="number"
                    {...register("age", { valueAsNumber: true })}
                    className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
                    placeholder="e.g., 28"
                  />
                </div>
                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-1">Gender</label>
                  <select
                    {...register("gender")}
                    className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500"
                  >
                    <option value="">Select</option>
                    {GENDER_OPTIONS.map((g) => (
                      <option key={g} value={g}>{g.replace(/_/g, " ")}</option>
                    ))}
                  </select>
                </div>
                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-1">Height (cm)</label>
                  <input
                    type="number"
                    {...register("height_cm", { valueAsNumber: true })}
                    className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500"
                    placeholder="e.g., 175"
                  />
                </div>
                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-1">Weight (kg)</label>
                  <input
                    type="number"
                    {...register("weight_kg", { valueAsNumber: true })}
                    className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500"
                    placeholder="e.g., 70"
                  />
                </div>
              </div>
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">Activity Level</label>
                <select
                  {...register("activity_level")}
                  className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500"
                >
                  <option value="">Select</option>
                  {ACTIVITY_LEVELS.map((a) => (
                    <option key={a} value={a}>{a.replace(/_/g, " ")}</option>
                  ))}
                </select>
              </div>
            </div>
          )}

          {step === 1 && (
            <div className="space-y-4">
              <h3 className="text-lg font-semibold">Dietary Preferences</h3>
              <p className="text-sm text-gray-500">Select all that apply</p>
              <ChipSelect
                options={DIETARY_OPTIONS}
                selected={formValues.dietary_preferences}
                onChange={(val) => setValue("dietary_preferences", val)}
              />
            </div>
          )}

          {step === 2 && (
            <div className="space-y-6">
              <div>
                <h3 className="text-lg font-semibold mb-1">Allergies</h3>
                <p className="text-sm text-gray-500 mb-3">Select all that apply</p>
                <ChipSelect
                  options={ALLERGY_OPTIONS}
                  selected={formValues.allergies}
                  onChange={(val) => setValue("allergies", val)}
                />
              </div>
              <div>
                <h3 className="text-lg font-semibold mb-1">Sensitivities</h3>
                <p className="text-sm text-gray-500 mb-3">Select all that apply</p>
                <ChipSelect
                  options={SENSITIVITY_OPTIONS}
                  selected={formValues.sensitivities}
                  onChange={(val) => setValue("sensitivities", val)}
                />
              </div>
            </div>
          )}

          {step === 3 && (
            <div className="space-y-4">
              <h3 className="text-lg font-semibold">Digestive Concerns</h3>
              <p className="text-sm text-gray-500">Select all that apply</p>
              <ChipSelect
                options={DIGESTIVE_OPTIONS}
                selected={formValues.digestive_concerns}
                onChange={(val) => setValue("digestive_concerns", val)}
              />
            </div>
          )}

          {step === 4 && (
            <div className="space-y-4">
              <h3 className="text-lg font-semibold">Lifestyle Factors</h3>
              <p className="text-sm text-gray-500">Select all that apply</p>
              <ChipSelect
                options={LIFESTYLE_OPTIONS}
                selected={formValues.lifestyle_factors}
                onChange={(val) => setValue("lifestyle_factors", val)}
              />
            </div>
          )}

          {step === 5 && (
            <div className="space-y-4">
              <h3 className="text-lg font-semibold">Wellness Goals</h3>
              <p className="text-sm text-gray-500">Select your goals</p>
              <GoalChips
                selected={formValues.goals}
                onChange={(val) => setValue("goals", val)}
              />
            </div>
          )}

          {step === 6 && (
            <div className="space-y-4">
              <h3 className="text-lg font-semibold">Monthly Budget</h3>
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">
                  How much do you want to spend monthly on supplements? (USD)
                </label>
                <input
                  type="number"
                  {...register("monthly_budget", { valueAsNumber: true })}
                  className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500"
                  placeholder="e.g., 50"
                  step="5"
                />
              </div>
            </div>
          )}
        </div>

        <div className="flex justify-between mt-6">
          {step > 0 ? (
            <button
              type="button"
              onClick={prev}
              className="px-6 py-2 border border-gray-300 rounded-lg text-gray-700 hover:bg-gray-50"
            >
              Back
            </button>
          ) : (
            <div />
          )}
          {step < STEPS.length - 1 ? (
            <button
              type="button"
              onClick={next}
              className="px-6 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700"
            >
              Next
            </button>
          ) : (
            <button
              type="submit"
              disabled={loading}
              className="px-6 py-2 bg-green-600 text-white rounded-lg hover:bg-green-700 disabled:opacity-50"
            >
              {loading ? "Saving..." : "Get Recommendations"}
            </button>
          )}
        </div>
      </form>
    </div>
  );
}
