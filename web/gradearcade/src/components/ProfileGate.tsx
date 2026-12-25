import { useEffect, useState } from "react";
import { api } from "../api";
import type { Profile } from "../types";

const AVATAR_COLORS = ["#6366f1", "#ec4899", "#10b981", "#f59e0b", "#06b6d4", "#8b5cf6"];

interface Props {
  onAuthenticated: (profile: Profile) => void;
}

export function ProfileGate({ onAuthenticated }: Props) {
  const [profiles, setProfiles] = useState<Profile[]>([]);
  const [loading, setLoading] = useState(true);
  const [creating, setCreating] = useState(false);
  const [pinTarget, setPinTarget] = useState<Profile | null>(null);
  const [pinInput, setPinInput] = useState("");
  const [error, setError] = useState("");

  // Create form state
  const [name, setName] = useState("");
  const [age, setAge] = useState("");
  const [newPin, setNewPin] = useState("");
  const [color, setColor] = useState(AVATAR_COLORS[0]);

  useEffect(() => {
    api.listProfiles()
      .then(setProfiles)
      .catch((e) => setError(e.message))
      .finally(() => setLoading(false));
  }, []);

  async function handleSelect(profile: Profile) {
    setError("");
    if (profile.has_pin) {
      setPinTarget(profile);
      setPinInput("");
      return;
    }
    try {
      const p = await api.selectProfile(profile.id);
      onAuthenticated(p);
    } catch (e: unknown) {
      setError((e as Error).message);
    }
  }

  async function handlePinSubmit(pin: string) {
    if (!pinTarget) return;
    setError("");
    try {
      const p = await api.selectProfile(pinTarget.id, pin);
      onAuthenticated(p);
    } catch (e: unknown) {
      setError((e as Error).message);
      setPinInput("");
    }
  }

  function handlePinDigit(d: string) {
    if (pinInput.length >= 4) return;
    const next = pinInput + d;
    setPinInput(next);
    if (next.length === 4) {
      void handlePinSubmit(next);
    }
  }

  async function handleCreate(e: React.FormEvent) {
    e.preventDefault();
    setError("");
    try {
      const p = await api.createProfile({
        name: name.trim(),
        age: Number(age),
        pin: newPin.trim() || undefined,
        avatar_color: color,
      });
      onAuthenticated(p);
    } catch (err: unknown) {
      setError((err as Error).message);
    }
  }

  return (
    <div className="min-h-dvh flex flex-col items-center justify-center p-6 safe-top safe-bottom">
      <div className="w-full max-w-md space-y-6">
        <div className="text-center space-y-2">
          <div className="inline-flex h-14 w-14 items-center justify-center rounded-2xl bg-indigo-500/20 border border-indigo-400/30 text-indigo-400 font-bold text-2xl">
            🕹️
          </div>
          <h1 className="text-3xl font-bold tracking-tight">GradeArcade</h1>
          <p className="text-sm text-slate-400">Select your profile or create a new player</p>
        </div>

        {error && (
          <div className="rounded-xl bg-rose-500/15 border border-rose-500/30 px-4 py-3 text-sm text-rose-300 text-center">
            {error}
          </div>
        )}

        {pinTarget ? (
          <div className="rounded-2xl bg-slate-900 border border-slate-800 p-6 space-y-5">
            <div className="flex items-center justify-between">
              <div className="flex items-center gap-3">
                <div
                  className="h-10 w-10 rounded-full flex items-center justify-center font-bold text-white"
                  style={{ backgroundColor: pinTarget.avatar_color }}
                >
                  {pinTarget.name[0]?.toUpperCase()}
                </div>
                <div>
                  <p className="font-semibold">{pinTarget.name}</p>
                  <p className="text-xs text-slate-400">Enter 4-digit PIN</p>
                </div>
              </div>
              <button onClick={() => setPinTarget(null)} className="p-2 text-slate-400 hover:text-white" aria-label="Close">
                <svg className="h-5 w-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                  <path d="M18 6 6 18" />
                  <path d="m6 6 12 12" />
                </svg>
              </button>
            </div>

            <div className="flex justify-center gap-3 py-2">
              {[0, 1, 2, 3].map((i) => (
                <div
                  key={i}
                  className={`h-4 w-4 rounded-full transition-all ${
                    i < pinInput.length ? "bg-indigo-400 scale-110" : "bg-slate-700"
                  }`}
                />
              ))}
            </div>

            <div className="grid grid-cols-3 gap-3">
              {["1", "2", "3", "4", "5", "6", "7", "8", "9", "", "0", "⌫"].map((key, idx) =>
                key === "" ? (
                  <div key={idx} />
                ) : (
                  <button
                    key={key}
                    onClick={() => (key === "⌫" ? setPinInput((p) => p.slice(0, -1)) : handlePinDigit(key))}
                    className="h-14 rounded-xl bg-slate-800 hover:bg-slate-700 active:scale-95 text-xl font-semibold transition"
                  >
                    {key}
                  </button>
                )
              )}
            </div>
          </div>
        ) : creating ? (
          <form onSubmit={handleCreate} className="rounded-2xl bg-slate-900 border border-slate-800 p-6 space-y-4">
            <div className="flex items-center justify-between">
              <h2 className="font-semibold text-lg">New Player</h2>
              <button type="button" onClick={() => setCreating(false)} className="p-1 text-slate-400 hover:text-white" aria-label="Close">
                <svg className="h-5 w-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                  <path d="M18 6 6 18" />
                  <path d="m6 6 12 12" />
                </svg>
              </button>
            </div>

            <div className="space-y-1">
              <label className="text-xs font-medium text-slate-400">Name</label>
              <input
                required
                maxLength={40}
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder="e.g. Karthik"
                className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3.5 py-2.5 text-base focus:outline-none focus:border-indigo-500"
              />
            </div>

            <div className="grid grid-cols-2 gap-3">
              <div className="space-y-1">
                <label className="text-xs font-medium text-slate-400">Age</label>
                <input
                  required
                  type="number"
                  min={3}
                  max={120}
                  value={age}
                  onChange={(e) => setAge(e.target.value)}
                  placeholder="32"
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3.5 py-2.5 text-base focus:outline-none focus:border-indigo-500"
                />
              </div>
              <div className="space-y-1">
                <label className="text-xs font-medium text-slate-400">4-Digit PIN (Optional)</label>
                <input
                  type="password"
                  inputMode="numeric"
                  pattern="\d{4}"
                  maxLength={4}
                  value={newPin}
                  onChange={(e) => setNewPin(e.target.value.replace(/\D/g, "").slice(0, 4))}
                  placeholder="••••"
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3.5 py-2.5 text-base focus:outline-none focus:border-indigo-500"
                />
              </div>
            </div>

            <div className="space-y-2">
              <label className="text-xs font-medium text-slate-400">Avatar Color</label>
              <div className="flex gap-2.5">
                {AVATAR_COLORS.map((c) => (
                  <button
                    key={c}
                    type="button"
                    onClick={() => setColor(c)}
                    className={`h-9 w-9 rounded-full transition ${
                      color === c ? "ring-2 ring-white ring-offset-2 ring-offset-slate-900 scale-110" : ""
                    }`}
                    style={{ backgroundColor: c }}
                  />
                ))}
              </div>
            </div>

            <button
              type="submit"
              className="w-full h-12 rounded-xl bg-indigo-600 hover:bg-indigo-500 active:scale-[0.99] font-semibold flex items-center justify-center gap-2 transition"
            >
              <svg className="h-5 w-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                <path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2" />
                <circle cx="9" cy="7" r="4" />
                <polyline points="16 11 18 13 22 9" />
              </svg>
              Create &amp; Play
            </button>
          </form>
        ) : (
          <div className="grid grid-cols-2 gap-3">
            {!loading &&
              profiles.map((p) => (
                <button
                  key={p.id}
                  onClick={() => handleSelect(p)}
                  className="group relative flex flex-col items-center gap-2.5 rounded-2xl bg-slate-900 border border-slate-800 hover:border-indigo-500/50 p-5 transition active:scale-95"
                >
                  {p.has_pin && (
                    <svg className="absolute top-3 right-3 h-4 w-4 text-slate-500" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                      <rect width="18" height="11" x="3" y="11" rx="2" ry="2" />
                      <path d="M7 11V7a5 5 0 0 1 10 0v4" />
                    </svg>
                  )}
                  <div
                    className="h-14 w-14 rounded-full flex items-center justify-center text-xl font-bold text-white shadow-lg"
                    style={{ backgroundColor: p.avatar_color }}
                  >
                    {p.name[0]?.toUpperCase()}
                  </div>
                  <div className="text-center">
                    <p className="font-semibold truncate max-w-[130px]">{p.name}</p>
                    <p className="text-xs text-slate-400">Age {p.age}</p>
                  </div>
                </button>
              ))}

            <button
              onClick={() => setCreating(true)}
              className="flex flex-col items-center justify-center gap-2 rounded-2xl border border-dashed border-slate-700 hover:border-indigo-400 p-5 text-slate-400 hover:text-indigo-300 transition active:scale-95 min-h-[140px]"
            >
              <div className="h-12 w-12 rounded-full bg-slate-900 flex items-center justify-center">
                <svg className="h-6 w-6" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                  <path d="M5 12h14" />
                  <path d="M12 5v14" />
                </svg>
              </div>
              <span className="text-sm font-medium">Add Player</span>
            </button>
          </div>
        )}

        <div className="text-center">
          <a href="/" className="text-xs font-medium text-slate-400 hover:text-white transition">
            ← Back to Games Portal
          </a>
        </div>
      </div>
    </div>
  );
}
