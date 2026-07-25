import { Link } from "react-router-dom";
import { useAuth } from "../context/AuthContext";

export default function HomePage() {
  const { isAuthenticated } = useAuth();

  return (
    <div className="min-h-[80vh] flex flex-col items-center justify-center text-center px-4">
      <h1 className="text-5xl font-bold text-gray-900 mb-4">
        Welcome to <span className="text-blue-600">VYTA</span>
      </h1>
      <p className="text-xl text-gray-600 mb-8 max-w-2xl">
        Your personalized wellness journey starts here. Tell us about yourself, and we will recommend
        the perfect supplements tailored to your goals, dietary needs, and budget.
      </p>
      <div className="flex gap-4">
        {isAuthenticated ? (
          <Link
            to="/onboarding"
            className="bg-blue-600 text-white px-8 py-3 rounded-lg text-lg font-medium hover:bg-blue-700 transition-colors"
          >
            Complete Your Profile
          </Link>
        ) : (
          <>
            <Link
              to="/register"
              className="bg-blue-600 text-white px-8 py-3 rounded-lg text-lg font-medium hover:bg-blue-700 transition-colors"
            >
              Get Started
            </Link>
            <Link
              to="/login"
              className="border border-gray-300 text-gray-700 px-8 py-3 rounded-lg text-lg font-medium hover:bg-gray-50 transition-colors"
            >
              Sign In
            </Link>
          </>
        )}
      </div>
      <div className="grid grid-cols-1 md:grid-cols-3 gap-8 mt-16 max-w-4xl w-full">
        <div className="text-center p-6">
          <div className="w-12 h-12 bg-blue-100 rounded-full flex items-center justify-center mx-auto mb-4">
            <span className="text-blue-600 text-xl">1</span>
          </div>
          <h3 className="font-semibold text-gray-900 mb-2">Tell Us About You</h3>
          <p className="text-sm text-gray-500">Complete a quick wellness profile with your goals and preferences.</p>
        </div>
        <div className="text-center p-6">
          <div className="w-12 h-12 bg-blue-100 rounded-full flex items-center justify-center mx-auto mb-4">
            <span className="text-blue-600 text-xl">2</span>
          </div>
          <h3 className="font-semibold text-gray-900 mb-2">Get Recommendations</h3>
          <p className="text-sm text-gray-500">Our smart engine matches you with the best supplements.</p>
        </div>
        <div className="text-center p-6">
          <div className="w-12 h-12 bg-blue-100 rounded-full flex items-center justify-center mx-auto mb-4">
            <span className="text-blue-600 text-xl">3</span>
          </div>
          <h3 className="font-semibold text-gray-900 mb-2">Feel the Difference</h3>
          <p className="text-sm text-gray-500">Start your personalized supplement routine today.</p>
        </div>
      </div>
    </div>
  );
}
