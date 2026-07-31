import { useState, useEffect, useMemo } from "react";
import { useNavigate } from "react-router-dom";
import { useAuth } from "../context/AuthContext";
import { api } from "../lib/api";
import {
  User,
  Heart,
  Target,
  Apple,
  AlertTriangle,
  Activity,
  LogOut,
  Loader2,
  Shield,
  Clock,
  Sparkles,
} from "lucide-react";

interface UserInfo {
  id: string;
  email: string;
  full_name?: string;
}

interface ProfileData {
  age?: number;
  gender?: string;
  height_cm?: number;
  weight_kg?: number;
  activity_level?: string;
  monthly_budget?: number;
  dietary_preferences?: string[];
  allergies?: string[];
  sensitivities?: string[];
  goals?: { name: string; priority: string }[];
}

interface Recommendation {
  product_id: string;
  name: string;
  brand: string;
  category: string;
  price: number;
  score: number;
  reason: string;
}

export default function KioskProfilePage() {
  const navigate = useNavigate();
  const { logout } = useAuth();
  const [time, setTime] = useState(new Date());
  const [user, setUser] = useState<UserInfo | null>(null);
  const [profile, setProfile] = useState<ProfileData | null>(null);
  const [recommendations, setRecommendations] = useState<Recommendation[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    const timer = setInterval(() => setTime(new Date()), 1000);
    return () => clearInterval(timer);
  }, []);

  useEffect(() => {
    const fetchData = async () => {
      setLoading(true);
      setError("");
      try {
        const me = await api.auth.me();
        setUser({ id: me.id, email: me.email, full_name: me.full_name });

        if (me.has_profile) {
          try {
            const prof = await api.profile.get();
            setProfile(prof);
          } catch {}
        }

        try {
          const recs = await api.recommendations.generate();
          setRecommendations(recs.recommendations || []);
        } catch {}
      } catch (err: any) {
        setError(err.message || "Failed to load profile");
      } finally {
        setLoading(false);
      }
    };
    fetchData();
  }, []);

  const formattedTime = useMemo(() => {
    return time.toLocaleTimeString("en-US", {
      hour: "2-digit",
      minute: "2-digit",
      hour12: true,
    });
  }, [time]);

  const formattedDate = useMemo(() => {
    return time.toLocaleDateString("en-US", {
      weekday: "long",
      month: "long",
      day: "numeric",
      year: "numeric",
    });
  }, [time]);

  const handleLogout = () => {
    logout();
    navigate("/");
  };

  const bmi = profile?.height_cm && profile?.weight_kg
    ? (profile.weight_kg / Math.pow(profile.height_cm / 100, 2)).toFixed(1)
    : null;

  return (
    <div className="relative w-screen h-screen overflow-hidden">
      {/* Background Image */}
      <div
        className="absolute inset-0 bg-cover bg-center bg-no-repeat"
        style={{ backgroundImage: "url('/kiosk-bg.png')" }}
      />

      {/* Main Content */}
      <div className="relative z-10 flex flex-col items-center justify-between h-full px-6 md:px-8 py-4">
        {/* Header */}
        <header className="flex flex-col items-center">
          <img
            src="/vyta-logo-2.png"
            alt="VYTA Logo"
            className="h-14 md:h-18 w-auto"
          />
          <div className="w-16 h-0.5 bg-gradient-to-r from-transparent via-[#057BE9] to-transparent mt-1.5" />
        </header>

        {/* Content */}
        <div className="flex-1 flex flex-col items-center w-full max-w-3xl overflow-y-auto py-2 scrollbar-hide">
          {loading ? (
            <div className="flex flex-col items-center gap-4 py-20">
              <Loader2 className="w-10 h-10 text-[#057BE9] animate-spin" />
              <p className="text-gray-500 text-sm">Loading your profile...</p>
            </div>
          ) : error ? (
            <div className="flex flex-col items-center gap-4 py-20">
              <div className="w-16 h-16 rounded-full bg-red-50 flex items-center justify-center">
                <AlertTriangle className="w-8 h-8 text-red-400" />
              </div>
              <p className="text-red-500 text-sm text-center">{error}</p>
              <button
                onClick={handleLogout}
                className="px-6 py-2.5 rounded-xl bg-gray-100 hover:bg-gray-200 text-gray-600 text-sm border border-gray-200 transition-all"
              >
                Return to home
              </button>
            </div>
          ) : (
            <div className="flex flex-col items-center gap-4 w-full">
              {/* Welcome Card */}
              <div className="w-full text-center p-5 rounded-2xl bg-white shadow-sm border border-gray-100">
                <div className="flex items-center justify-center gap-3 mb-2">
                  <div className="w-12 h-12 rounded-full bg-[#057BE9]/10 flex items-center justify-center border border-[#057BE9]/20">
                    <User className="w-6 h-6 text-[#057BE9]" />
                  </div>
                  <div className="text-left">
                    <h2 className="text-xl md:text-2xl font-bold text-gray-900 leading-tight">
                      Welcome{user?.full_name ? `, ${user.full_name}` : ""}
                    </h2>
                    <p className="text-gray-400 text-xs mt-0.5">{user?.email}</p>
                  </div>
                </div>
                <div className="flex items-center justify-center gap-2 mt-3">
                  <Shield className="w-3.5 h-3.5 text-emerald-500" />
                  <span className="text-emerald-600 text-[11px] font-medium">Authenticated via Kiosk</span>
                </div>
              </div>

              {/* Profile Stats */}
              {profile && (
                <div className="w-full">
                  <h3 className="text-gray-400 text-[10px] uppercase tracking-widest mb-2.5 flex items-center gap-2 font-semibold">
                    <Activity className="w-3.5 h-3.5 text-[#057BE9]" /> Health Overview
                  </h3>
                  <div className="grid grid-cols-2 md:grid-cols-4 gap-2.5 w-full">
                    {profile.age && (
                      <div className="flex flex-col items-center gap-1.5 p-3.5 rounded-xl bg-white shadow-sm border border-gray-100">
                        <User className="w-4 h-4 text-[#057BE9]" />
                        <span className="text-gray-900 text-lg font-bold">{profile.age}</span>
                        <span className="text-gray-400 text-[9px] uppercase tracking-wider font-medium">Age</span>
                      </div>
                    )}
                    {bmi && (
                      <div className="flex flex-col items-center gap-1.5 p-3.5 rounded-xl bg-white shadow-sm border border-gray-100">
                        <Activity className="w-4 h-4 text-[#057BE9]" />
                        <span className="text-gray-900 text-lg font-bold">{bmi}</span>
                        <span className="text-gray-400 text-[9px] uppercase tracking-wider font-medium">BMI</span>
                      </div>
                    )}
                    {profile.activity_level && (
                      <div className="flex flex-col items-center gap-1.5 p-3.5 rounded-xl bg-white shadow-sm border border-gray-100">
                        <Heart className="w-4 h-4 text-[#057BE9]" />
                        <span className="text-gray-900 text-sm font-bold capitalize">{profile.activity_level}</span>
                        <span className="text-gray-400 text-[9px] uppercase tracking-wider font-medium">Activity</span>
                      </div>
                    )}
                    {profile.monthly_budget && (
                      <div className="flex flex-col items-center gap-1.5 p-3.5 rounded-xl bg-white shadow-sm border border-gray-100">
                        <Apple className="w-4 h-4 text-[#057BE9]" />
                        <span className="text-gray-900 text-lg font-bold">${profile.monthly_budget}</span>
                        <span className="text-gray-400 text-[9px] uppercase tracking-wider font-medium">Budget</span>
                      </div>
                    )}
                  </div>
                </div>
              )}

              {/* Goals */}
              {profile?.goals && profile.goals.length > 0 && (
                <div className="w-full p-4 rounded-xl bg-white shadow-sm border border-gray-100">
                  <h3 className="text-gray-400 text-[10px] uppercase tracking-widest mb-2.5 flex items-center gap-2 font-semibold">
                    <Target className="w-3.5 h-3.5 text-[#057BE9]" /> Your Goals
                  </h3>
                  <div className="flex flex-wrap gap-2">
                    {profile.goals.map((goal, i) => (
                      <span
                        key={i}
                        className="px-3 py-1.5 rounded-full bg-[#057BE9]/10 text-[#057BE9] text-xs font-semibold border border-[#057BE9]/15"
                      >
                        {goal.name}
                      </span>
                    ))}
                  </div>
                </div>
              )}

              {/* Allergies */}
              {profile?.allergies && profile.allergies.length > 0 && (
                <div className="w-full p-4 rounded-xl bg-white shadow-sm border border-gray-100">
                  <h3 className="text-gray-400 text-[10px] uppercase tracking-widest mb-2.5 flex items-center gap-2 font-semibold">
                    <AlertTriangle className="w-3.5 h-3.5 text-amber-500" /> Allergies
                  </h3>
                  <div className="flex flex-wrap gap-2">
                    {profile.allergies.map((a, i) => (
                      <span
                        key={i}
                        className="px-3 py-1.5 rounded-full bg-amber-50 text-amber-600 text-xs font-semibold border border-amber-200"
                      >
                        {a}
                      </span>
                    ))}
                  </div>
                </div>
              )}

              {/* Dietary Preferences */}
              {profile?.dietary_preferences && profile.dietary_preferences.length > 0 && (
                <div className="w-full p-4 rounded-xl bg-white shadow-sm border border-gray-100">
                  <h3 className="text-gray-400 text-[10px] uppercase tracking-widest mb-2.5 flex items-center gap-2 font-semibold">
                    <Apple className="w-3.5 h-3.5 text-emerald-500" /> Dietary Preferences
                  </h3>
                  <div className="flex flex-wrap gap-2">
                    {profile.dietary_preferences.map((d, i) => (
                      <span
                        key={i}
                        className="px-3 py-1.5 rounded-full bg-emerald-50 text-emerald-600 text-xs font-semibold border border-emerald-200"
                      >
                        {d}
                      </span>
                    ))}
                  </div>
                </div>
              )}

              {/* Recommendations */}
              {recommendations.length > 0 && (
                <div className="w-full">
                  <h3 className="text-gray-400 text-[10px] uppercase tracking-widest mb-2.5 flex items-center gap-2 font-semibold">
                    <Sparkles className="w-3.5 h-3.5 text-[#057BE9]" /> Recommended For You
                  </h3>
                  <div className="grid grid-cols-1 md:grid-cols-2 gap-2.5">
                    {recommendations.slice(0, 4).map((rec) => (
                      <div
                        key={rec.product_id}
                        className="flex items-center gap-3 p-3 rounded-xl bg-white shadow-sm border border-gray-100"
                      >
                        <div className="w-10 h-10 rounded-lg bg-[#057BE9]/10 flex items-center justify-center shrink-0 border border-[#057BE9]/15">
                          <Apple className="w-5 h-5 text-[#057BE9]" />
                        </div>
                        <div className="flex flex-col min-w-0">
                          <span className="text-gray-900 text-sm font-semibold truncate">{rec.name}</span>
                          <span className="text-gray-400 text-[10px]">{rec.brand} &middot; ${rec.price}</span>
                          {rec.reason && (
                            <span className="text-gray-300 text-[9px] mt-0.5 truncate">{rec.reason}</span>
                          )}
                        </div>
                      </div>
                    ))}
                  </div>
                </div>
              )}

              {/* No profile message */}
              {!profile && (
                <div className="w-full text-center p-6 rounded-xl bg-white shadow-sm border border-gray-100">
                  <p className="text-gray-400 text-sm">No profile data yet. Complete your wellness profile on the mobile app to see personalized insights here.</p>
                </div>
              )}
            </div>
          )}
        </div>

        {/* Footer */}
        <footer className="w-full">
          <div className="relative w-full flex items-center justify-between px-6 py-3 rounded-xl bg-white shadow-sm border border-gray-100">
            <div className="flex items-center gap-3">
              <Clock className="w-4 h-4 text-gray-300" />
              <div className="flex flex-col">
                <span className="text-gray-900 text-lg font-bold tracking-wide">
                  {formattedTime}
                </span>
                <span className="text-gray-400 text-[10px] font-light">
                  {formattedDate}
                </span>
              </div>
            </div>
            <button
              onClick={handleLogout}
              className="flex items-center gap-2 px-4 py-2.5 rounded-xl bg-red-50 hover:bg-red-100 border border-red-200 transition-all"
            >
              <LogOut className="w-4 h-4 text-red-400" />
              <span className="text-red-500 text-xs font-semibold">Sign Out</span>
            </button>
          </div>
        </footer>
      </div>
    </div>
  );
}
