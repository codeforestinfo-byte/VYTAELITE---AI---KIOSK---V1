import { useState, useEffect, useCallback, useMemo } from "react";
import { useNavigate } from "react-router-dom";
import {
  Hand,
  Brain,
  HeartPulse,
  Lock,
  Package,
} from "lucide-react";

const FEATURES = [
  {
    icon: Package,
    title: "Premium Products",
    desc: "Curated wellness essentials",
  },
  {
    icon: Brain,
    title: "AI-Powered Guidance",
    desc: "Personalized recommendations",
  },
  {
    icon: HeartPulse,
    title: "Health Insights",
    desc: "Track your wellness journey",
  },
  {
    icon: Lock,
    title: "Trusted & Secure",
    desc: "Your data, protected",
  },
] as const;

export default function KioskWelcomePage() {
  const navigate = useNavigate();
  const [time, setTime] = useState(new Date());
  const [touched, setTouched] = useState(false);

  useEffect(() => {
    const timer = setInterval(() => setTime(new Date()), 1000);
    return () => clearInterval(timer);
  }, []);

  const handleTouch = useCallback(() => {
    if (!touched) {
      setTouched(true);
      setTimeout(() => navigate("/kiosk-login"), 600);
    }
  }, [touched, navigate]);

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

  return (
    <div
      className="kiosk-mode relative w-screen h-screen overflow-hidden cursor-pointer select-none"
      onClick={handleTouch}
      onTouchStart={handleTouch}
    >
      {/* Background Image */}
      <div
        className="absolute inset-0 bg-cover bg-center bg-no-repeat"
        style={{ backgroundImage: "url('/kiosk-bg.png')" }}
      />

      {/* Main Content */}
      <div className="relative z-10 flex flex-col items-center justify-between h-full px-8 py-10">
        {/* Header - VYTA Logo */}
        <header className="flex flex-col items-center opacity-0 animate-fade-in">
          <div className="relative">
            <img
              src="/vyta-logo-2.png"
              alt="VYTA Logo"
              className="h-28 md:h-36 w-auto drop-shadow-lg"
              style={{
                filter: "drop-shadow(0 4px 20px rgba(5, 123, 233, 0.3))",
              }}
            />
          </div>
          <div className="w-24 h-0.5 bg-gradient-to-r from-transparent via-vyta-blue to-transparent mt-3" />
        </header>

        {/* Hero Section */}
        <section className="flex flex-col items-center text-center mt-6 opacity-0 animate-fade-in-up" style={{ animationDelay: "0.2s" }}>
          <h2 className="text-5xl font-bold leading-tight text-vyta-navy max-w-lg">
            Your Wellness.
            <br />
            <span className="text-gradient">Smarter, Together.</span>
          </h2>
          <p className="mt-4 text-lg text-vyta-navy/60 max-w-md font-light">
            Premium products. Smart guidance. Better you.
          </p>
        </section>

        {/* Center Wellness Button */}
        <div className="relative flex items-center justify-center my-6 opacity-0 animate-fade-in-up" style={{ animationDelay: "0.4s" }}>
          {/* Outer pulse rings */}
          <div className="absolute w-72 h-72 rounded-full border border-vyta-blue/20 kiosk-pulse-ring" />
          <div className="absolute w-80 h-80 rounded-full border border-vyta-blue/10 kiosk-pulse-ring" style={{ animationDelay: "1s" }} />

          {/* Rotating ring */}
          <div className="absolute w-64 h-64 kiosk-ring-rotate">
            <svg viewBox="0 0 200 200" className="w-full h-full">
              <defs>
                <linearGradient id="ring-gradient" x1="0%" y1="0%" x2="100%" y2="100%">
                  <stop offset="0%" stopColor="#057BE9" stopOpacity="0.8" />
                  <stop offset="50%" stopColor="#057BE9" stopOpacity="0.1" />
                  <stop offset="100%" stopColor="#057BE9" stopOpacity="0.6" />
                </linearGradient>
              </defs>
              <circle
                cx="100"
                cy="100"
                r="95"
                fill="none"
                stroke="url(#ring-gradient)"
                strokeWidth="2"
                strokeDasharray="120 80"
              />
            </svg>
          </div>

          {/* Main button */}
          <button
            className="relative z-10 w-48 h-48 md:w-56 md:h-56 rounded-full bg-gradient-to-br from-[#032E5A] via-[#0A2540] to-[#061B30] flex items-center justify-center glow-ring animate-breathe transition-all duration-300 hover:scale-105 active:scale-95"
            onClick={(e) => {
              e.stopPropagation();
              handleTouch();
            }}
          >
            <div className="absolute inset-2 rounded-full bg-white/5 backdrop-blur-sm" />
            <div className="relative flex flex-col items-center gap-2">
              <img
                src="/vyta-icon-white.png"
                alt="VYTA Icon"
                className="w-20 h-20 md:w-24 md:h-24 object-contain drop-shadow-lg"
              />
              <span className="text-white/90 text-sm font-semibold tracking-widest uppercase">
                Begin
              </span>
            </div>
          </button>
        </div>

        {/* Standby Message */}
        <div className="flex flex-col items-center gap-3 opacity-0 animate-fade-in-up" style={{ animationDelay: "0.6s" }}>
          <p className="text-sm font-medium text-vyta-navy/50 tracking-wider uppercase">
            Kiosk is in Standby Mode
          </p>
          <p className="text-base text-vyta-navy/70 font-medium">
            Touch anywhere to begin
          </p>
          {/* Animated hand icon */}
          <div className="mt-1 animate-hand-tap">
            <Hand className="w-8 h-8 text-vyta-blue/60" strokeWidth={1.5} />
          </div>
        </div>

        {/* Features */}
        <section className="flex items-start justify-center w-full max-w-3xl mt-6 opacity-0 animate-fade-in-up" style={{ animationDelay: "0.7s" }}>
          {FEATURES.map((feature, i) => (
            <div key={feature.title} className="flex items-start">
              <div
                className="flex flex-col items-center text-center gap-3 px-6 opacity-0 animate-fade-in-up"
                style={{ animationDelay: `${0.8 + i * 0.12}s` }}
              >
                <div className="w-16 h-16 rounded-full bg-vyta-blue/10 flex items-center justify-center">
                  <feature.icon className="w-8 h-8 text-vyta-blue" strokeWidth={1.8} />
                </div>
                <div className="flex flex-col gap-1">
                  <span className="text-sm font-semibold text-vyta-navy">
                    {feature.title}
                  </span>
                  <span className="text-xs text-vyta-navy/45 font-light leading-tight">
                    {feature.desc}
                  </span>
                </div>
              </div>
              {i < FEATURES.length - 1 && (
                <div className="w-px h-20 bg-gradient-to-b from-transparent via-vyta-blue/20 to-transparent self-center" />
              )}
            </div>
          ))}
        </section>

        {/* Footer */}
        <footer className="w-full opacity-0 animate-fade-in-up" style={{ animationDelay: "1.2s" }}>
          <div className="relative w-full flex items-center justify-between px-8 py-4">
            <div className="flex flex-col">
              <span className="text-white text-2xl font-bold tracking-wide drop-shadow-sm">
                {formattedTime}
              </span>
              <span className="text-white/60 text-xs font-light">
                {formattedDate}
              </span>
            </div>
            <div className="flex flex-col items-end gap-1">
              <img
                src="/vyta-logo-white.png"
                alt="VYTA"
                className="h-16 md:h-18 w-auto opacity-80"
              />
            </div>
          </div>
        </footer>
      </div>
    </div>
  );
}
