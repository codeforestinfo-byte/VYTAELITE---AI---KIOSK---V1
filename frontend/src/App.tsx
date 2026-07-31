import { Routes, Route } from "react-router-dom";
import ProtectedRoute from "./components/ProtectedRoute";
import HomePage from "./pages/HomePage";
import LoginPage from "./pages/LoginPage";
import RegisterPage from "./pages/RegisterPage";
import OnboardingPage from "./pages/OnboardingPage";
import RecommendationsPage from "./pages/RecommendationsPage";
import ProductDetailPage from "./pages/ProductDetailPage";
import KioskWelcomePage from "./pages/KioskWelcomePage";
import KioskLoginPage from "./pages/KioskLoginPage";
import KioskProfilePage from "./pages/KioskProfilePage";

function App() {
  return (
    <Routes>
      {/* Kiosk welcome — the first screen */}
      <Route path="/" element={<KioskWelcomePage />} />

      {/* Kiosk login — QR scan & PIN entry */}
      <Route path="/kiosk-login" element={<KioskLoginPage />} />

      {/* Kiosk profile — after login */}
      <Route path="/kiosk-profile" element={<KioskProfilePage />} />

      {/* Standard web app routes */}
      <Route path="/home" element={<HomePage />} />
      <Route path="/login" element={<LoginPage />} />
      <Route path="/register" element={<RegisterPage />} />
      <Route
        path="/onboarding"
        element={
          <ProtectedRoute>
            <OnboardingPage />
          </ProtectedRoute>
        }
      />
      <Route
        path="/recommendations"
        element={
          <ProtectedRoute>
            <RecommendationsPage />
          </ProtectedRoute>
        }
      />
      <Route
        path="/products/:id"
        element={
          <ProtectedRoute>
            <ProductDetailPage />
          </ProtectedRoute>
        }
      />
    </Routes>
  );
}

export default App;
