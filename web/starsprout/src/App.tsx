import { useEffect, useState } from "react";
import { api } from "./api";
import { ProfileGate } from "./components/ProfileGate";
import { sfx, speak } from "./sound";
import type { Activity, ActivitySummary, Grade, PlayerStats, Profile } from "./types";

const GRADE_LABELS: Record<Grade, string> = {
  prek: "Pre-K", k: "K", "1": "1", "2": "2", "3": "3", "4": "4", "5": "5",
};

export default function App() {
  const [profile, setProfile] = useState<Profile | null>(null);
  const [booting, setBooting] = useState(true);
  const [grade, setGrade] = useState<Grade>("prek");
  const [activities, setActivities] = useState<ActivitySummary[]>([]);
  const [stats, setStats] = useState<PlayerStats | null>(null);
  const [active, setActive] = useState<Activity | null>(null);
  const [error, setError] = useState("");

  useEffect(() => {
    api.me().then(setProfile).catch(() => setProfile(null)).finally(() => setBooting(false));
  }, []);

  useEffect(() => {
    api.listActivities(grade).then((d) => setActivities(d.activities)).catch((e) => setError(e.message));
  }, [grade]);

  const refreshStats = () => { api.getStats().then(setStats).catch(() => {}); };
  useEffect(() => { if (profile) refreshStats(); }, [profile]);

  if (booting) return <div className="min-h-dvh flex items-center justify-center text-slate-400">Loading…</div>;
  if (!profile) return <ProfileGate onAuthenticated={setProfile} />;

  if (active) {
    return (
      <ExplorerView
        activity={active}
        onExit={(reload) => { setActive(null); if (reload) refreshStats(); }}
      />
    );
  }

  const clearMap = new Map(stats?.clears.map((c) => [c.activityId, c.blooms]) ?? []);

  return (
    <div className="min-h-dvh max-w-md mx-auto flex flex-col p-4 safe-top safe-bottom space-y-4">
      <header className="flex items-center justify-between gap-2">
        <div className="flex items-center gap-2.5">
          <div className="h-10 w-10 rounded-full flex items-center justify-center font-bold text-white" style={{ backgroundColor: profile.avatar_color }}>
            {profile.name[0]?.toUpperCase()}
          </div>
          <div>
            <h1 className="text-base font-black text-white leading-tight">StarSprout · <span className="text-emerald-300">{profile.name}</span></h1>
            <div className="text-xs text-slate-300">🌼 {stats?.starsPlanted ?? 0} blooms · 📖 {stats?.storiesRead ?? 0} stories · 🔥 {stats?.streakDays ?? 0}d</div>
          </div>
        </div>
        <div className="flex items-center gap-1.5 shrink-0">
          <a href="/" className="px-2.5 py-1.5 rounded-xl bg-slate-900 border border-slate-700 text-xs font-bold text-slate-200 hover:text-white">← Portal</a>
          <button onClick={async () => { await api.logout(); setProfile(null); setStats(null); }} className="px-2.5 py-1.5 rounded-xl bg-slate-900 border border-slate-700 text-xs font-bold text-slate-300">Switch</button>
        </div>
      </header>

      {error && <div className="p-3 rounded-xl bg-rose-950/70 border border-rose-700 text-rose-200 text-sm">{error}</div>}

      {/* Calm Grade Strip */}
      <div className="flex gap-1.5 overflow-x-auto pb-1">
        {(["prek", "k", "1", "2", "3", "4", "5"] as Grade[]).map((g) => (
          <button
            key={g}
            onClick={() => { setGrade(g); sfx.pop(); }}
            className={`px-3.5 py-2 rounded-2xl text-xs font-extrabold whitespace-nowrap border transition ${
              grade === g ? "bg-emerald-500 border-emerald-300 text-slate-950" : "bg-slate-900/80 border-slate-800 text-slate-300"
            }`}
          >
            {g === "prek" || g === "k" ? GRADE_LABELS[g] : `Gr ${GRADE_LABELS[g]}`}
          </button>
        ))}
      </div>

      {/* Star Garden Banner */}
      <div className="rounded-2xl bg-slate-900/75 border border-emerald-500/30 p-3.5 flex items-center justify-between">
        <div>
          <div className="text-xs font-bold text-emerald-300">Your Calm Star Garden</div>
          <div className="text-xs text-slate-400">No timers, no stress — grow at your own pace.</div>
        </div>
        <div className="text-lg tracking-wider">
          {(stats?.starsPlanted ?? 0) > 0 ? "🌼".repeat(Math.min(5, stats?.starsPlanted ?? 0)) : "🌱"}
        </div>
      </div>

      {/* Activity Cards */}
      <section className="space-y-3">
        {activities.map((a) => {
          const blooms = clearMap.get(a.id) ?? 0;
          return (
            <button
              key={a.id}
              onClick={() => api.getActivity(a.id).then(setActive).catch((e) => setError(e.message))}
              className="w-full p-4 rounded-3xl bg-slate-900/85 border border-slate-800 hover:border-emerald-400/50 text-left flex items-center gap-3.5 transition active:scale-[0.98]"
            >
              <div className="h-14 w-14 rounded-2xl flex items-center justify-center text-3xl shrink-0" style={{ backgroundColor: `${a.color}25`, border: `1px solid ${a.color}55` }}>
                {a.emoji}
              </div>
              <div className="flex-1">
                <div className="flex items-center justify-between">
                  <span className="text-[11px] uppercase font-bold tracking-wider" style={{ color: a.color }}>{a.kind}</span>
                  <span className="text-xs font-bold text-amber-300">{blooms > 0 ? `${a.flowerEmoji} ×${blooms}` : "Explore →"}</span>
                </div>
                <div className="font-extrabold text-white">{a.title}</div>
                <div className="text-xs text-slate-400">{a.subtitle}</div>
              </div>
            </button>
          );
        })}
      </section>
    </div>
  );
}

function ExplorerView({ activity, onExit }: { activity: Activity; onExit: (reload: boolean) => void }) {
  const [stepIdx, setStepIdx] = useState(0);
  const [feedback, setFeedback] = useState<string>("");
  const [solved, setSolved] = useState(false);
  const [finished, setFinished] = useState<null | { xpEarned: number; flower: string }>(null);

  const step = activity.steps[stepIdx];
  const needsChoice = Boolean(step?.choices && step.choices.length > 0);

  useEffect(() => {
    if (step?.speak) speak(step.speak);
  }, [step]);

  async function next() {
    if (stepIdx + 1 >= activity.steps.length) {
      sfx.win();
      const res = await api.completeActivity(activity.id).catch(() => ({ xpEarned: 25, flower: activity.flowerEmoji }));
      setFinished(res);
    } else {
      setStepIdx(stepIdx + 1);
      setSolved(false);
      setFeedback("");
    }
  }

  function pick(choice: string) {
    if (choice === step.answer) {
      sfx.good();
      setSolved(true);
      setFeedback("Wonderful! You found it ✨");
    } else {
      sfx.pop();
      setFeedback(step.hint || "Good try — tap again gently!");
    }
  }

  if (finished) {
    return (
      <div className="min-h-dvh flex items-center justify-center p-5 safe-top safe-bottom">
        <div className="w-full max-w-sm rounded-3xl bg-slate-900 border border-emerald-500/40 p-7 text-center space-y-4">
          <div className="text-6xl">{finished.flower}</div>
          <h2 className="text-2xl font-black text-emerald-300">A New Bloom Grew!</h2>
          <p className="text-sm text-slate-300">You finished <strong>{activity.title}</strong> · +{finished.xpEarned} XP</p>
          <button onClick={() => onExit(true)} className="w-full py-3.5 rounded-2xl bg-emerald-500 text-slate-950 font-black">Return to Garden</button>
        </div>
      </div>
    );
  }

  return (
    <div className="min-h-dvh max-w-md mx-auto flex flex-col justify-between p-5 safe-top safe-bottom">
      <div className="flex items-center justify-between">
        <button onClick={() => onExit(false)} className="px-3 py-1.5 rounded-xl bg-slate-900 border border-slate-700 text-xs font-bold">← Back</button>
        <div className="text-xs font-bold text-emerald-300">{step.title} · {stepIdx + 1}/{activity.steps.length}</div>
        <button onClick={() => speak(step.speak || step.text)} className="px-3 py-1.5 rounded-xl bg-amber-500/20 border border-amber-400/40 text-xs font-bold text-amber-200">🔊 Listen</button>
      </div>

      <div className="rounded-3xl bg-slate-900/90 border border-emerald-500/30 p-7 text-center space-y-4 shadow-xl my-4">
        {step.visual && <div className="text-5xl leading-relaxed tracking-wider">{step.visual}</div>}
        <p className="text-xl font-bold text-white leading-relaxed">{step.text}</p>
        {feedback && <p className={`text-sm font-bold ${solved ? "text-emerald-300" : "text-amber-300"}`}>{feedback}</p>}
      </div>

      <div className="space-y-3">
        {needsChoice && !solved && (
          <div className="grid grid-cols-1 gap-2.5">
            {step.choices!.map((c) => (
              <button key={c} onClick={() => pick(c)} className="py-4 rounded-2xl bg-slate-800 hover:bg-slate-700 border-2 border-slate-600 text-lg font-extrabold text-white transition active:scale-[0.98]">
                {c}
              </button>
            ))}
          </div>
        )}
        {(!needsChoice || solved) && (
          <button onClick={next} className="w-full py-4 rounded-2xl bg-emerald-500 hover:bg-emerald-400 text-slate-950 text-lg font-black transition active:scale-[0.98]">
            {stepIdx + 1 >= activity.steps.length ? `Plant ${activity.flowerEmoji} & Finish` : "Next Page →"}
          </button>
        )}
      </div>
    </div>
  );
}
