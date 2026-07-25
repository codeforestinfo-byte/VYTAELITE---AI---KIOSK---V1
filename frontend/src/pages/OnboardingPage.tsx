import OnboardingForm from "../components/OnboardingForm";

export default function OnboardingPage() {
  return (
    <div className="py-8 px-4">
      <h2 className="text-2xl font-bold text-center text-gray-900 mb-6">
        Tell Us About Yourself
      </h2>
      <OnboardingForm />
    </div>
  );
}
