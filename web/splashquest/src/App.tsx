import { useEffect, useRef, useState } from "react";
import { api } from "./api";
import { ProfileGate } from "./components/ProfileGate";
import { sfx, speak } from "./sound";
import type { Critter, Grade, Mode, PlayerStats, Profile, Session, Subject, World } from "./types";

export default function App() {
  const [profile, setProfile] = useState<Profile | null>(null);
  const [booting, setBooting] = useState(true);
  const [worlds, setWorlds] = useState<World[]>([]);
  const [critters, setCritters] = useState<Critter[]>([]);
  const [stats, setStats] = useState<PlayerStats | null>(null);
  const [tab, setTab] = useState<"play" | "buddies">("play");
  const [grade, setGrade] = useState<Grade>("prek");
  const [subject, setSubject] = useState<Subject>("math");
  const [mode, setMode] = useState<Mode>("bubble");
  const [session, setSession] = useState<Session | null>(null);
  const [error, setError] = useState("");

  useEffect(() => {
    api.me().then(setProfile).catch(() => setProfile(null)).finally(() => setBooting(false));
    api.getWorlds().then((d) => { setWorlds(d.worlds); setCritters(d.critters); }).catch((e) => setError(e.message));
  }, []);

  const refreshStats = () => {
    api.getStats().then(setStats).catch(() => {});
  };

  useEffect(() => {
    if (profile) refreshStats();
  }, [profile]);

  if (booting) return <div className="min-h-dvh flex items-center justify-center text-slate-400">Loading…</div>;
  if (!profile) return <ProfileGate onAuthenticated={setProfile} />;

  const activeCritter = critters.find((c) => c.id === stats?.activeCritter) ?? critters[0] ?? { id: "otter", name: "Pip Otter", emoji: "🦦", color: "#06b6d4", cost: 0 };

  if (session) {
    return (
      <PlayScreen
        session={session}
        critter={activeCritter}
        onExit={(reload) => {
          setSession(null);
          if (reload) refreshStats();
        }}
      />
    );
  }

  const masteryMap = new Map(stats?.mastery.map((m) => [`${m.grade}:${m.subject}`, m]) ?? []);
  const unlockedSet = new Set(stats?.unlockedCritters ?? ["otter"]);

  return (
    <div className="min-h-dvh max-w-md mx-auto flex flex-col p-4 safe-top safe-bottom space-y-4">
      <header className="flex items-center justify-between gap-2">
        <div className="flex items-center gap-2.5">
          <div className="h-10 w-10 rounded-full flex items-center justify-center text-xl shadow-lg" style={{ backgroundColor: profile.avatar_color }}>
            {activeCritter.emoji}
          </div>
          <div>
            <h1 className="text-base font-black text-white leading-tight">SplashQuest · <span className="text-cyan-300">{profile.name}</span></h1>
            <div className="text-xs text-slate-300">{stats?.rank ?? "Puddle Paddler"} · 🪙 {stats?.coins ?? 0} · ⭐ {stats?.totalStars ?? 0} · 🔥 {stats?.streakDays ?? 0}d</div>
          </div>
        </div>
        <div className="flex items-center gap-1.5 shrink-0">
          <a href="/" className="px-2.5 py-1.5 rounded-xl bg-slate-900/90 border border-slate-700 text-slate-200 hover:text-white text-xs font-bold">← Portal</a>
          <button
            onClick={async () => { await api.logout(); setProfile(null); setStats(null); }}
            className="px-2.5 py-1.5 rounded-xl bg-slate-900/90 border border-slate-700 text-slate-300 hover:text-white text-xs font-bold"
            title="Switch Profile"
          >
            Switch
          </button>
        </div>
      </header>

      {error && <div className="p-3 rounded-xl bg-rose-950/80 border border-rose-700 text-rose-200 text-sm">{error}</div>}

      <nav className="grid grid-cols-2 gap-1.5 p-1 rounded-2xl bg-slate-900/80 border border-slate-800">
        <button onClick={() => setTab("play")} className={`py-2 rounded-xl text-xs font-extrabold ${tab === "play" ? "bg-cyan-500 text-slate-950" : "text-slate-300"}`}>🌊 Play Mini-Games</button>
        <button onClick={() => setTab("buddies")} className={`py-2 rounded-xl text-xs font-extrabold ${tab === "buddies" ? "bg-cyan-500 text-slate-950" : "text-slate-300"}`}>🦦 Critter Cove ({unlockedSet.size}/{critters.length})</button>
      </nav>

      {tab === "play" ? (
        <div className="space-y-4">
          <section className="rounded-2xl bg-slate-900/80 border border-cyan-500/30 p-3.5 space-y-3">
            <div className="grid grid-cols-2 gap-2">
              <button onClick={() => setSubject("math")} className={`py-2.5 rounded-xl font-extrabold text-sm border ${subject === "math" ? "bg-cyan-500 border-cyan-300 text-slate-950" : "bg-slate-800 border-slate-700 text-slate-200"}`}>➕ Math</button>
              <button onClick={() => setSubject("english")} className={`py-2.5 rounded-xl font-extrabold text-sm border ${subject === "english" ? "bg-pink-500 border-pink-300 text-white" : "bg-slate-800 border-slate-700 text-slate-200"}`}>📖 English</button>
            </div>
            <div className="grid grid-cols-3 gap-2">
              {([["bubble", "🫧 Bubble Pop"], ["feed", "🍪 Feed Buddy"], ["race", "🏁 Splash Race"]] as [Mode, string][]).map(([m, label]) => (
                <button key={m} onClick={() => setMode(m)} className={`py-2 px-1 rounded-xl text-[11px] font-bold border ${mode === m ? "bg-amber-400 border-amber-200 text-slate-950" : "bg-slate-800 border-slate-700 text-slate-300"}`}>{label}</button>
              ))}
            </div>
          </section>

          <section className="space-y-2">
            {worlds.map((w) => {
              const m = masteryMap.get(`${w.grade}:${subject}`);
              const active = grade === w.grade;
              return (
                <button
                  key={w.grade}
                  onClick={() => { setGrade(w.grade); sfx.pop(); api.startSession(w.grade, subject, mode, 8).then(setSession).catch((e) => setError(e.message)); }}
                  className={`w-full p-3.5 rounded-2xl border text-left flex items-center justify-between transition active:scale-[0.98] ${active ? "bg-slate-800/95 border-cyan-400/70" : "bg-slate-900/80 border-slate-800 hover:border-cyan-500/40"}`}
                >
                  <div>
                    <div className="flex items-center gap-2">
                      <span className="px-2 py-0.5 rounded-lg text-[11px] font-black text-slate-950" style={{ backgroundColor: w.color }}>{w.label}</span>
                      <span className="text-[11px] text-slate-400">{w.ageBand}</span>
                    </div>
                    <div className="text-sm font-bold text-white mt-1">{subject === "math" ? w.mathSkill : w.englishSkill}</div>
                  </div>
                  <div className="text-right">
                    <div className="text-xs text-amber-300 font-bold">{m ? `⭐ ${m.stars}` : "NEW"}</div>
                    <div className="text-[11px] text-slate-400">{m ? `Best ${m.bestPct}%` : "Tap to play →"}</div>
                  </div>
                </button>
              );
            })}
          </section>
        </div>
      ) : (
        <section className="grid grid-cols-2 gap-3">
          {critters.map((c) => {
            const owned = unlockedSet.has(c.id);
            const selected = stats?.activeCritter === c.id;
            return (
              <button
                key={c.id}
                onClick={async () => {
                  try {
                    await api.selectCritter(c.id);
                    sfx.good();
                    refreshStats();
                    setError("");
                  } catch (e) {
                    setError((e as Error).message);
                    sfx.bad();
                  }
                }}
                className={`p-4 rounded-2xl border flex flex-col items-center gap-2 transition active:scale-95 ${selected ? "bg-cyan-950/70 border-cyan-400" : owned ? "bg-slate-900 border-slate-700" : "bg-slate-900/50 border-slate-800"}`}
              >
                <div className="text-5xl anim-bob">{c.emoji}</div>
                <div className="font-extrabold text-sm text-white">{c.name}</div>
                <div className="text-xs font-bold">
                  {selected ? <span className="text-cyan-300">Active Buddy ✓</span> : owned ? <span className="text-emerald-300">Use Buddy</span> : <span className="text-amber-300">🪙 {c.cost} Coins</span>}
                </div>
              </button>
            );
          })}
        </section>
      )}
    </div>
  );
}

function PlayScreen({ session, critter, onExit }: { session: Session; critter: Critter; onExit: (reload: boolean) => void }) {
  const [idx, setIdx] = useState(0);
  const [correct, setCorrect] = useState(0);
  const [picked, setPicked] = useState<string | null>(null);
  const [streak, setStreak] = useState(0);
  const [rival1, setRival1] = useState(10);
  const [rival2, setRival2] = useState(8);
  const [done, setDone] = useState<null | { stars: number; coinsEarned: number; xpEarned: number }>(null);
  const startRef = useRef(0);

  useEffect(() => { startRef.current = Date.now(); }, []);

  const q = session.questions[idx];
  const progress = Math.round(((idx + (picked === q?.answer ? 1 : 0)) / session.questions.length) * 100);

  function choose(c: string) {
    if (picked !== null || done) return;
    setPicked(c);
    const ok = c === q.answer;
    const nextCorrect = correct + (ok ? 1 : 0);
    if (ok) {
      setCorrect(nextCorrect);
      setStreak((s) => s + 1);
      sfx.good();
    } else {
      setStreak(0);
      sfx.bad();
    }
    setRival1((r) => Math.min(95, r + Math.round(Math.random() * 14 + 4)));
    setRival2((r) => Math.min(92, r + Math.round(Math.random() * 12 + 3)));

    window.setTimeout(async () => {
      if (idx + 1 >= session.questions.length) {
        sfx.win();
        const res = await api.completeSession({
          grade: session.grade,
          subject: session.subject,
          mode: session.mode,
          correctCount: nextCorrect,
          totalQuestions: session.questions.length,
          durationMs: Math.max(1000, Date.now() - startRef.current),
        }).catch(() => ({ stars: nextCorrect >= 6 ? 3 : 2, coinsEarned: nextCorrect * 5, xpEarned: nextCorrect * 12 }));
        setDone(res);
      } else {
        setIdx(idx + 1);
        setPicked(null);
      }
    }, 650);
  }

  if (done) {
    return (
      <div className="min-h-dvh flex items-center justify-center p-5 safe-top safe-bottom">
        <div className="w-full max-w-sm rounded-3xl bg-slate-900 border border-cyan-500/40 p-6 text-center space-y-4 anim-pop">
          <div className="text-6xl anim-bob">{critter.emoji}</div>
          <div className="text-3xl">{"⭐".repeat(Math.max(1, done.stars))}</div>
          <h2 className="text-2xl font-black text-cyan-300">Splash-tastic!</h2>
          <p className="text-sm text-slate-300">{correct}/{session.questions.length} correct · +🪙 {done.coinsEarned} · +{done.xpEarned} XP</p>
          <button onClick={() => onExit(true)} className="w-full py-3.5 rounded-2xl bg-cyan-500 hover:bg-cyan-400 text-slate-950 font-black">Back to Map</button>
        </div>
      </div>
    );
  }

  return (
    <div className="min-h-dvh max-w-md mx-auto flex flex-col justify-between p-4 safe-top safe-bottom gap-3">
      <div className="flex items-center justify-between">
        <button onClick={() => onExit(false)} className="px-3 py-1.5 rounded-xl bg-slate-900 border border-slate-700 text-xs font-bold">← Exit</button>
        <div className="text-xs font-bold text-cyan-300 uppercase">{session.mode} · Q {idx + 1}/{session.questions.length}</div>
        <div className="text-xs font-bold text-amber-300">🔥 {streak}</div>
      </div>

      {/* Mode Visual Header */}
      {session.mode === "race" ? (
        <div className="rounded-2xl bg-slate-900/90 border border-cyan-500/30 p-3 space-y-2">
          {[[critter.emoji, progress, "bg-cyan-400"], ["🐢", rival1, "bg-emerald-500"], ["🦀", rival2, "bg-rose-400"]].map(([em, pct, col], i) => (
            <div key={i} className="relative h-7 rounded-full bg-slate-800 overflow-hidden">
              <div className={`h-full ${col} opacity-35 transition-all duration-500`} style={{ width: `${pct}%` }} />
              <span className="absolute top-0.5 text-lg transition-all duration-500" style={{ left: `calc(${Math.min(88, Number(pct))}%)` }}>{em}</span>
            </div>
          ))}
        </div>
      ) : (
        <div className="flex flex-col items-center gap-1 py-2">
          <div className="text-6xl anim-bob">{critter.emoji}</div>
          <div className="text-xs font-bold text-cyan-200">{session.mode === "feed" ? `Feed ${critter.name} the right answer!` : `Pop the right bubble!`}</div>
        </div>
      )}

      {/* Question Card */}
      <div className="rounded-3xl bg-slate-900/90 border border-slate-700 p-5 text-center space-y-2 shadow-xl">
        {q.visual && <div className="text-4xl tracking-wider">{q.visual}</div>}
        <div className="text-2xl font-black text-white">{q.prompt}</div>
        {q.hint && <div className="text-xs text-slate-400">{q.hint}</div>}
        <button onClick={() => speak(q.speak || q.prompt)} className="mt-1 px-3 py-1 rounded-full bg-slate-800 text-xs font-bold text-cyan-300">🔊 Read Aloud</button>
      </div>

      {/* Mode-Themed Answer Choices */}
      <div className="grid grid-cols-2 gap-3 pb-2">
        {q.choices.map((c) => {
          const right = picked !== null && c === q.answer;
          const wrong = picked === c && c !== q.answer;
          return (
            <button
              key={c}
              onClick={() => choose(c)}
              className={`py-5 px-3 font-black text-xl border-2 transition active:scale-95 ${session.mode === "bubble" ? "rounded-full" : "rounded-2xl"} ${
                right ? "bg-emerald-500 border-emerald-200 text-slate-950" :
                wrong ? "bg-rose-500 border-rose-200 text-white" :
                session.mode === "feed" ? "bg-amber-500/15 border-amber-400/50 text-amber-100" :
                "bg-cyan-500/15 border-cyan-400/50 text-white"
              }`}
            >
              {session.mode === "feed" ? `🍪 ${c}` : c}
            </button>
          );
        })}
      </div>
    </div>
  );
}
