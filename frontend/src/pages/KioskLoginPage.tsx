import { useState, useEffect, useRef, useCallback, useMemo } from "react";
import { useNavigate } from "react-router-dom";
import { useAuth } from "../context/AuthContext";
import { api } from "../lib/api";
import { Html5Qrcode } from "html5-qrcode";
import {
  ArrowLeft,
  ScanLine,
  RectangleEllipsis,
  AlertCircle,
  Loader2,
  Clock,
} from "lucide-react";

type Mode = "select" | "qr" | "pin";

const QR_ELEMENT_ID = "kiosk-qr-reader";

function playTone(frequency: number, duration: number, volume = 0.3, type: OscillatorType = "sine") {
  try {
    const ctx = new (window.AudioContext || (window as any).webkitAudioContext)();
    const osc = ctx.createOscillator();
    const gain = ctx.createGain();
    osc.type = type;
    osc.frequency.value = frequency;
    gain.gain.setValueAtTime(volume, ctx.currentTime);
    gain.gain.exponentialRampToValueAtTime(0.001, ctx.currentTime + duration);
    osc.connect(gain);
    gain.connect(ctx.destination);
    osc.start(ctx.currentTime);
    osc.stop(ctx.currentTime + duration);
  } catch {}
}

function playScanStartBeep() {
  playTone(880, 0.08, 0.2);
  setTimeout(() => playTone(1100, 0.1, 0.25), 80);
}

function playScanSuccessBeep() {
  try {
    const ctx = new (window.AudioContext || (window as any).webkitAudioContext)();

    const playNote = (freq: number, start: number, dur: number, vol: number, type: OscillatorType = "sine") => {
      const osc = ctx.createOscillator();
      const gain = ctx.createGain();
      osc.type = type;
      osc.frequency.value = freq;
      gain.gain.setValueAtTime(0, ctx.currentTime + start);
      gain.gain.linearRampToValueAtTime(vol, ctx.currentTime + start + 0.01);
      gain.gain.exponentialRampToValueAtTime(0.001, ctx.currentTime + start + dur);
      osc.connect(gain);
      gain.connect(ctx.destination);
      osc.start(ctx.currentTime + start);
      osc.stop(ctx.currentTime + start + dur);
    };

    playNote(1047, 0, 0.08, 0.25, "triangle");
    playNote(1319, 0.06, 0.08, 0.25, "triangle");
    playNote(1568, 0.12, 0.25, 0.3, "triangle");
  } catch {}
}

function playErrorBeep() {
  playTone(330, 0.15, 0.2, "square");
  setTimeout(() => playTone(262, 0.2, 0.2, "square"), 150);
}

function playScanningPulse() {
  playTone(1047, 0.06, 0.08, "sine");
}

export default function KioskLoginPage() {
  const navigate = useNavigate();
  const { login } = useAuth();
  const [mode, setMode] = useState<Mode>("select");
  const [time, setTime] = useState(new Date());
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  const [email, setEmail] = useState("");
  const [pin, setPin] = useState("");
  const [pinStep, setPinStep] = useState<"email" | "pin">("email");

  const scannerRef = useRef<Html5Qrcode | null>(null);
  const scanPulseRef = useRef<ReturnType<typeof setInterval> | null>(null);

  useEffect(() => {
    const timer = setInterval(() => setTime(new Date()), 1000);
    return () => clearInterval(timer);
  }, []);

  useEffect(() => {
    return () => {
      if (scanPulseRef.current) clearInterval(scanPulseRef.current);
      stopScanner();
    };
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

  const stopScanner = useCallback(async () => {
    if (scanPulseRef.current) {
      clearInterval(scanPulseRef.current);
      scanPulseRef.current = null;
    }
    try {
      if (scannerRef.current) {
        const state = scannerRef.current.getState();
        if (state === 2) {
          await scannerRef.current.stop();
        }
        scannerRef.current.clear();
        scannerRef.current = null;
      }
    } catch {}
  }, []);

  const startScanPulse = useCallback(() => {
    if (scanPulseRef.current) return;
    playScanningPulse();
    scanPulseRef.current = setInterval(() => {
      playScanningPulse();
    }, 800);
  }, []);

  const qrProcessingRef = useRef(false);

  const handleQrVerify = useCallback(async (token: string) => {
    if (qrProcessingRef.current) return;
    qrProcessingRef.current = true;

    if (scanPulseRef.current) {
      clearInterval(scanPulseRef.current);
      scanPulseRef.current = null;
    }

    playScanSuccessBeep();
    setLoading(true);
    setError("");
    try {
      const res = await api.auth.verifyQr(token);
      if (res.requires_pin) {
        setError("Permanent QR detected. Please enter your PIN for security.");
        setEmail(res.email || "");
        setPinStep("pin");
        setMode("pin");
      } else if (res.access_token) {
        login(res.access_token);
        navigate("/kiosk-profile");
        return;
      } else {
        setError("Authentication pending. Please use PIN login with your email.");
        setPinStep("email");
        setEmail(res.email || "");
        setMode("pin");
      }
    } catch (err: any) {
      playErrorBeep();
      setError(err.message || "QR scan failed. Please try PIN login.");
      setPinStep("email");
      setMode("pin");
    } finally {
      setLoading(false);
    }
  }, [login, navigate]);

  const startQrScanner = useCallback(async () => {
    setError("");
    setMode("qr");
    playScanStartBeep();

    await new Promise((r) => setTimeout(r, 200));

    try {
      const html5Qrcode = new Html5Qrcode(QR_ELEMENT_ID);
      scannerRef.current = html5Qrcode;

      await html5Qrcode.start(
        { facingMode: "environment" },
        {
          fps: 10,
          qrbox: { width: 220, height: 220 },
          aspectRatio: 1.0,
        },
        async (decodedText) => {
          if (qrProcessingRef.current) return;
          try {
            await html5Qrcode.stop();
          } catch {}
          handleQrVerify(decodedText);
        },
        () => {}
      );
      startScanPulse();
    } catch (err: any) {
      console.error("QR scan error:", err);
      setError("Camera access denied. Please use PIN login instead.");
    }
  }, [handleQrVerify, startScanPulse]);

  const handlePinLogin = async () => {
    if (!email || pin.length < 4) {
      setError("Please enter your email and PIN");
      return;
    }
    setLoading(true);
    setError("");
    try {
      const res = await api.auth.loginPin(email, pin);
      login(res.access_token);
      navigate("/kiosk-profile");
    } catch (err: any) {
      setError(err.message || "Invalid email or PIN");
      setPin("");
    } finally {
      setLoading(false);
    }
  };

  const handlePinKey = (key: string) => {
    if (key === "back") {
      setPin((p) => p.slice(0, -1));
    } else if (key === "clear") {
      setPin("");
    } else if (pin.length < 6) {
      setPin((p) => p + key);
    }
  };

  const goBack = async () => {
    qrProcessingRef.current = false;
    await stopScanner();
    setError("");
    setPin("");
    setEmail("");
    setPinStep("email");
    setMode("select");
  };

  const pinKeys = ["1", "2", "3", "4", "5", "6", "7", "8", "9", "clear", "0", "back"];

  return (
    <div className="kiosk-mode relative w-screen h-screen overflow-hidden">
      {/* Background Image */}
      <div
        className="absolute inset-0 bg-cover bg-center bg-no-repeat"
        style={{ backgroundImage: "url('/kiosk-bg.png')" }}
      />

      {/* Main Content */}
      <div className="relative z-10 flex flex-col items-center justify-between h-full px-8 py-8">
        {/* Header */}
        <header className="flex flex-col items-center">
          <img
            src="/vyta-logo-2.png"
            alt="VYTA Logo"
            className="h-20 md:h-24 w-auto"
          />
          <div className="w-20 h-0.5 bg-gradient-to-r from-transparent via-[#057BE9] to-transparent mt-2" />
        </header>

        {/* Content Area */}
        <div className="flex-1 flex flex-col items-center justify-center w-full max-w-lg">
          {mode === "select" && (
            <div className="flex flex-col items-center gap-8">
              <h2 className="text-3xl md:text-4xl font-bold text-center text-[#0A3D6B]">
                Sign In to <span className="text-[#057BE9]">VYTA</span>
              </h2>
              <p className="text-base text-gray-400 text-center">
                Choose your preferred sign-in method
              </p>

              <div className="flex gap-6 w-full">
                <button
                  onClick={startQrScanner}
                  className="flex-1 flex flex-col items-center gap-4 p-8 rounded-2xl bg-white shadow-sm border border-gray-200 hover:shadow-md hover:border-[#057BE9]/30 transition-all duration-300 hover:scale-105 active:scale-95"
                >
                  <div className="w-16 h-16 rounded-full bg-[#057BE9]/10 flex items-center justify-center">
                    <ScanLine className="w-8 h-8 text-[#057BE9]" strokeWidth={1.8} />
                  </div>
                  <div className="flex flex-col items-center gap-1">
                    <span className="text-[#0A3D6B] text-lg font-semibold">Scan QR</span>
                    <span className="text-gray-400 text-xs">Use VYTA mobile app</span>
                  </div>
                </button>

                <button
                  onClick={() => { setMode("pin"); setPinStep("email"); setError(""); }}
                  className="flex-1 flex flex-col items-center gap-4 p-8 rounded-2xl bg-white shadow-sm border border-gray-200 hover:shadow-md hover:border-[#057BE9]/30 transition-all duration-300 hover:scale-105 active:scale-95"
                >
                  <div className="w-16 h-16 rounded-full bg-[#057BE9]/10 flex items-center justify-center">
                    <RectangleEllipsis className="w-8 h-8 text-[#057BE9]" strokeWidth={1.8} />
                  </div>
                  <div className="flex flex-col items-center gap-1">
                    <span className="text-[#0A3D6B] text-lg font-semibold">Enter PIN</span>
                    <span className="text-gray-400 text-xs">Use email & PIN</span>
                  </div>
                </button>
              </div>
            </div>
          )}

          {mode === "qr" && (
            <div className="flex flex-col items-center gap-6 w-full">
              {error && (
                <div className="flex items-center gap-2 bg-red-50 border border-red-200 text-red-500 px-4 py-3 rounded-xl text-sm w-full">
                  <AlertCircle className="w-4 h-4 shrink-0" />
                  {error}
                </div>
              )}

              <div className="relative w-72 h-72 md:w-80 md:h-80 rounded-2xl overflow-hidden border-2 border-[#057BE9]/30 bg-gray-900">
                <div id={QR_ELEMENT_ID} className="w-full h-full" />
                <div className="absolute inset-0 pointer-events-none flex items-center justify-center">
                  <div className="w-52 h-52 border-2 border-[#057BE9]/50 rounded-lg relative">
                    <div className="absolute -top-0.5 -left-0.5 w-6 h-6 border-t-[3px] border-l-[3px] border-[#057BE9] rounded-tl-lg" />
                    <div className="absolute -top-0.5 -right-0.5 w-6 h-6 border-t-[3px] border-r-[3px] border-[#057BE9] rounded-tr-lg" />
                    <div className="absolute -bottom-0.5 -left-0.5 w-6 h-6 border-b-[3px] border-l-[3px] border-[#057BE9] rounded-bl-lg" />
                    <div className="absolute -bottom-0.5 -right-0.5 w-6 h-6 border-b-[3px] border-r-[3px] border-[#057BE9] rounded-br-lg" />
                  </div>
                </div>
              </div>

              <p className="text-sm text-gray-400 text-center">
                Open VYTA mobile app &gt; Menu &gt; Kiosk Login to show your QR code
              </p>

              <button
                onClick={goBack}
                className="flex items-center gap-2 text-gray-400 hover:text-[#0A3D6B] transition-colors"
              >
                <ArrowLeft className="w-4 h-4" />
                <span className="text-sm">Back</span>
              </button>
            </div>
          )}

          {mode === "pin" && (
            <div className="flex flex-col items-center gap-6 w-full">
              <h2 className="text-2xl md:text-3xl font-bold text-[#0A3D6B]">
                {pinStep === "email" ? "Enter Your Email" : "Enter Your PIN"}
              </h2>

              {error && (
                <div className="flex items-center gap-2 bg-red-50 border border-red-200 text-red-500 px-4 py-3 rounded-xl text-sm w-full">
                  <AlertCircle className="w-4 h-4 shrink-0" />
                  {error}
                </div>
              )}

              {pinStep === "email" ? (
                <div className="w-full">
                  <input
                    type="email"
                    value={email}
                    onChange={(e) => setEmail(e.target.value)}
                    placeholder="your@email.com"
                    className="w-full px-6 py-4 text-center text-lg text-[#0A3D6B] bg-white border border-gray-200 rounded-xl focus:outline-none focus:border-[#057BE9]/50 focus:ring-2 focus:ring-[#057BE9]/20 placeholder:text-gray-300"
                    autoFocus
                    onKeyDown={(e) => {
                      if (e.key === "Enter" && email) {
                        setPinStep("pin");
                        setError("");
                      }
                    }}
                  />
                  <button
                    onClick={() => {
                      if (email) {
                        setPinStep("pin");
                        setError("");
                      }
                    }}
                    disabled={!email}
                    className="w-full mt-4 py-3 rounded-xl bg-[#057BE9] text-white font-semibold disabled:opacity-30 transition-all hover:bg-[#0468CC] active:scale-[0.98]"
                  >
                    Continue
                  </button>
                </div>
              ) : (
                <>
                  <div className="flex gap-3">
                    {Array.from({ length: 6 }).map((_, i) => (
                      <div
                        key={i}
                        className={`w-12 h-12 rounded-xl flex items-center justify-center text-xl font-bold transition-all ${
                          i < pin.length
                            ? "bg-[#057BE9] text-white scale-105"
                            : "bg-gray-100 text-gray-300 border border-gray-200"
                        }`}
                      >
                        {i < pin.length ? "\u2022" : ""}
                      </div>
                    ))}
                  </div>

                  <div className="grid grid-cols-3 gap-3 w-full max-w-xs">
                    {pinKeys.map((key) => (
                      <button
                        key={key}
                        onClick={() => {
                          handlePinKey(key);
                          setError("");
                        }}
                        className={`h-14 rounded-xl text-xl font-semibold transition-all active:scale-95 ${
                          key === "clear"
                            ? "bg-red-50 text-red-400 hover:bg-red-100 border border-red-200"
                            : key === "back"
                            ? "bg-gray-100 text-gray-400 hover:bg-gray-200 border border-gray-200"
                            : "bg-white text-[#0A3D6B] hover:bg-gray-50 border border-gray-200 shadow-sm"
                        }`}
                      >
                        {key === "clear" ? "CLR" : key === "back" ? "\u232B" : key}
                      </button>
                    ))}
                  </div>

                  <button
                    onClick={handlePinLogin}
                    disabled={pin.length < 4 || loading}
                    className="w-full py-3 rounded-xl bg-[#057BE9] text-white font-semibold disabled:opacity-30 transition-all hover:bg-[#0468CC] active:scale-[0.98]"
                  >
                    {loading ? (
                      <Loader2 className="w-5 h-5 animate-spin mx-auto" />
                    ) : (
                      "Sign In"
                    )}
                  </button>

                  <button
                    onClick={goBack}
                    className="flex items-center gap-2 text-gray-400 hover:text-[#0A3D6B] transition-colors"
                  >
                    <ArrowLeft className="w-4 h-4" />
                    <span className="text-sm">Back</span>
                  </button>
                </>
              )}
            </div>
          )}
        </div>

        {/* Footer */}
        <footer className="w-full">
          <div className="relative w-full flex items-center justify-between px-8 py-4 rounded-xl bg-white shadow-sm border border-gray-100">
            <div className="flex items-center gap-3">
              <Clock className="w-4 h-4 text-gray-300" />
              <div className="flex flex-col">
                <span className="text-gray-900 text-2xl font-bold tracking-wide">
                  {formattedTime}
                </span>
                <span className="text-gray-400 text-xs font-light">
                  {formattedDate}
                </span>
              </div>
            </div>
            <div className="flex flex-col items-end gap-1">
              <img
                src="/vyta-logo-white.png"
                alt="VYTA"
                className="h-12 md:h-14 w-auto opacity-80"
              />
            </div>
          </div>
        </footer>
      </div>
    </div>
  );
}
