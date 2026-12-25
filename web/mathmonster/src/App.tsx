import { useEffect, useState } from "react";
import { api } from "./api";
import { BattleScreen } from "./components/BattleScreen";
import { MonsterSprite } from "./components/MonsterSprite";
import { ProfileGate } from "./components/ProfileGate";
import type { Battle, Boss, PlayerStats, Profile, Realm, Topic } from "./types";

type Tab = "realms" | "arena" | "duel" | "trophies";

const TOPICS: Topic[] = ["all", "addition", "subtraction", "multiplication", "division", "fractions", "decimals", "algebra"];

export default function App() {
  const [profile, setProfile] = useState<Profile | null>(null);
  const [booting, setBooting] = useState(true);

  const [tab, setTab] = useState<Tab>("realms");
  const [realms, setRealms] = useState<Realm[]>([]);
  const [bosses, setBosses] = useState<Boss[]>([]);
  const [stats, setStats] = useState<PlayerStats | null>(null);
  const [activeBattle, setActiveBattle] = useState<Battle | null>(null);
  const [error, setError] = useState<string | null>(null);

  // Arena & Duel config
  const [grade, setGrade] = useState(3);
  const [topic, setTopic] = useState<Topic>("all");
  const [count, setCount] = useState(12);
  const [duelSeed, setDuelSeed] = useState("");

  useEffect(() => {
    api.me()
      .then(setProfile)
      .catch(() => setProfile(null))
      .finally(() => setBooting(false));
  }, []);

  useEffect(() => {
    api.getRealms().then((data) => {
      setRealms(data.realms);
      setBosses(data.bosses);
    }).catch((e) => setError(e.message));
  }, []);

  const loadStats = () => {
    api.getStats().then(setStats).catch(() => {});
  };

  useEffect(() => {
    if (profile) {
      loadStats();
    }
  }, [profile]);

  if (booting) {
    return <div className="min-h-dvh flex items-center justify-center text-slate-400">Loading...</div>;
  }

  if (!profile) {
    return <ProfileGate onAuthenticated={setProfile} />;
  }

  if (activeBattle) {
    return (
      <BattleScreen
        battle={activeBattle}
        playerName={profile.name}
        onExit={(refresh) => {
          setActiveBattle(null);
          if (refresh) loadStats();
        }}
      />
    );
  }

  const trophyMap = new Map(stats?.trophies.map((t) => [t.bossId, t]) ?? []);

  return (
    <div className="min-h-dvh max-w-md mx-auto flex flex-col p-4 safe-top safe-bottom space-y-4">
      {/* Header */}
      <header className="flex items-center justify-between gap-2">
        <div className="flex items-center gap-2.5">
          <div
            className="h-9 w-9 rounded-full flex items-center justify-center font-bold text-sm text-white shrink-0"
            style={{ backgroundColor: profile.avatar_color }}
          >
            {profile.name[0]?.toUpperCase()}
          </div>
          <div>
            <h1 className="text-base font-black tracking-tight text-white leading-tight">
              Math Monster · <span className="text-indigo-300">{profile.name}</span>
            </h1>
            <div className="text-xs text-slate-400">
              {stats?.rank ?? "Math Apprentice"} · {stats?.totalXp ?? 0} XP · 🔥 {stats?.dailyStreak ?? 0}d
            </div>
          </div>
        </div>

        <div className="flex items-center gap-1.5 shrink-0">
          <a
            href="/"
            className="p-2 rounded-xl bg-slate-900 border border-slate-800 text-slate-300 hover:text-white transition"
            title="Back to Portal"
            aria-label="Back to Portal"
          >
            <svg className="h-4 w-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
              <path d="M15 21v-8a1 1 0 0 0-1-1h-4a1 1 0 0 0-1 1v8" />
              <path d="M3 10a2 2 0 0 1 .709-1.528l7-5.999a2 2 0 0 1 2.582 0l7 5.999A2 2 0 0 1 21 10v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z" />
            </svg>
          </a>
          <button
            onClick={async () => {
              await api.logout();
              setProfile(null);
              setStats(null);
              setActiveBattle(null);
            }}
            className="p-2 rounded-xl bg-slate-900 border border-slate-800 text-slate-400 hover:text-white transition"
            title="Switch Profile"
            aria-label="Switch Profile"
          >
            <svg className="h-4 w-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
              <path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4" />
              <polyline points="16 17 21 12 16 7" />
              <line x1="21" x2="9" y1="12" y2="12" />
            </svg>
          </button>
        </div>
      </header>

      {error && (
        <div className="p-3 rounded-xl bg-rose-950 border border-rose-700 text-rose-200 text-sm">
          {error}
        </div>
      )}

      {/* Navigation Tabs */}
      <nav className="grid grid-cols-4 gap-1.5 p-1 rounded-2xl bg-slate-900 border border-slate-800">
        {(
          [
            ["realms", "Realms"],
            ["arena", "Arena"],
            ["duel", "Daily/1v1"],
            ["trophies", "Trophies"],
          ] as [Tab, string][]
        ).map(([id, label]) => (
          <button
            key={id}
            onClick={() => setTab(id)}
            className={`py-2 rounded-xl text-xs font-bold transition ${
              tab === id ? "bg-indigo-500 text-white shadow" : "text-slate-400 hover:text-white"
            }`}
          >
            {label}
          </button>
        ))}
      </nav>

      {/* Tab 1: Quest Realms */}
      {tab === "realms" && (
        <div className="space-y-4">
          {realms.map((realm) => (
            <section key={realm.id} className="rounded-2xl bg-slate-900 border border-slate-800 p-4 space-y-3">
              <div className="flex items-center justify-between">
                <div>
                  <h2 className="font-extrabold text-white">{realm.name}</h2>
                  <p className="text-xs text-slate-400">{realm.description}</p>
                </div>
                <span className="px-2.5 py-1 rounded-lg text-xs font-bold bg-slate-800 text-slate-200 border border-slate-700">
                  Gr {realm.minGrade}–{realm.maxGrade}
                </span>
              </div>

              <div className="grid grid-cols-2 gap-2.5">
                {realm.bossIds.map((bid) => {
                  const boss = bosses.find((b) => b.id === bid);
                  if (!boss) return null;
                  const defeated = trophyMap.has(boss.id);

                  return (
                    <button
                      key={boss.id}
                      onClick={() => api.startBoss(boss.id).then(setActiveBattle).catch((e) => setError(e.message))}
                      className="flex flex-col items-center p-3 rounded-2xl bg-slate-800/80 hover:bg-slate-800 border border-slate-700 text-center transition active:scale-[0.98]"
                    >
                      <MonsterSprite spriteKey={boss.spriteKey} state="idle" size={76} />
                      <div className="mt-1 font-bold text-sm text-white">
                        {boss.name} {defeated ? "🏆" : ""}
                      </div>
                      <div className="text-[11px] text-slate-400">{boss.title}</div>
                      <div className="mt-1.5 text-[11px] font-semibold text-amber-300">
                        Gr {boss.grade} · {boss.maxHp} HP
                      </div>
                    </button>
                  );
                })}
              </div>
            </section>
          ))}
        </div>
      )}

      {/* Tab 2: Custom Battle Arena */}
      {tab === "arena" && (
        <section className="rounded-2xl bg-slate-900 border border-slate-800 p-4 space-y-4">
          <div>
            <label className="text-xs font-bold text-slate-400">Grade Level: {grade}</label>
            <div className="grid grid-cols-4 gap-2 mt-2">
              {[1, 2, 3, 4, 5, 6, 7, 8].map((g) => (
                <button
                  key={g}
                  onClick={() => setGrade(g)}
                  className={`py-2 rounded-xl font-bold text-sm border ${
                    grade === g ? "bg-indigo-500 border-indigo-400 text-white" : "bg-slate-800 border-slate-700 text-slate-300"
                  }`}
                >
                  Gr {g}
                </button>
              ))}
            </div>
          </div>

          <div>
            <label className="text-xs font-bold text-slate-400">Topic</label>
            <div className="grid grid-cols-2 gap-2 mt-2">
              {TOPICS.map((t) => (
                <button
                  key={t}
                  onClick={() => setTopic(t)}
                  className={`py-2 rounded-xl font-bold text-xs capitalize border ${
                    topic === t ? "bg-emerald-600 border-emerald-400 text-white" : "bg-slate-800 border-slate-700 text-slate-300"
                  }`}
                >
                  {t}
                </button>
              ))}
            </div>
          </div>

          <div>
            <label className="text-xs font-bold text-slate-400">Questions: {count}</label>
            <input
              type="range"
              min={5}
              max={25}
              step={5}
              value={count}
              onChange={(e) => setCount(Number(e.target.value))}
              className="w-full mt-2 accent-indigo-500"
            />
          </div>

          <button
            onClick={() => api.startArena("arena", grade, topic, count).then(setActiveBattle).catch((e) => setError(e.message))}
            className="w-full py-3.5 rounded-2xl bg-indigo-500 hover:bg-indigo-400 font-extrabold text-white shadow-lg"
          >
            Start Battle Arena
          </button>
        </section>
      )}

      {/* Tab 3: Daily Challenge & 1v1 Seeded Duel */}
      {tab === "duel" && (
        <div className="space-y-4">
          <section className="rounded-2xl bg-slate-900 border border-slate-800 p-4 space-y-3">
            <h2 className="font-extrabold text-white">📅 Today's Daily Challenge</h2>
            <p className="text-xs text-slate-400">Same 12 questions for everyone on the same grade today.</p>
            <div className="flex items-center gap-2">
              <select
                value={grade}
                onChange={(e) => setGrade(Number(e.target.value))}
                className="px-3 py-2.5 rounded-xl bg-slate-800 border border-slate-700 text-sm font-bold text-white"
              >
                {[1, 2, 3, 4, 5, 6, 7, 8].map((g) => (
                  <option key={g} value={g}>Grade {g}</option>
                ))}
              </select>
              <button
                onClick={() => api.startDaily(grade).then(setActiveBattle).catch((e) => setError(e.message))}
                className="flex-1 py-2.5 rounded-xl bg-amber-500 hover:bg-amber-400 font-extrabold text-slate-950"
              >
                Play Daily
              </button>
            </div>
          </section>

          <section className="rounded-2xl bg-slate-900 border border-slate-800 p-4 space-y-3">
            <h2 className="font-extrabold text-white">⚔️ 1v1 Seeded Duel</h2>
            <p className="text-xs text-slate-400">Leave blank to create a new duel code, or paste a friend's code to race the exact same questions.</p>
            <input
              placeholder="Optional Duel Code (e.g. A1B2C3D4)"
              value={duelSeed}
              onChange={(e) => setDuelSeed(e.target.value.toUpperCase())}
              className="w-full px-3 py-2.5 rounded-xl bg-slate-800 border border-slate-700 font-mono text-sm text-white placeholder:text-slate-500"
            />
            <button
              onClick={() => api.startArena("duel", grade, "all", 12, duelSeed || undefined).then(setActiveBattle).catch((e) => setError(e.message))}
              className="w-full py-3 rounded-xl bg-violet-500 hover:bg-violet-400 font-extrabold text-white"
            >
              {duelSeed ? `Join Duel ${duelSeed}` : "Create New 1v1 Duel"}
            </button>
          </section>
        </div>
      )}

      {/* Tab 4: Trophies */}
      {tab === "trophies" && (
        <section className="grid grid-cols-2 gap-3">
          {bosses.map((boss) => {
            const trophy = trophyMap.get(boss.id);
            return (
              <div
                key={boss.id}
                className={`p-3 rounded-2xl border text-center ${
                  trophy ? "bg-slate-900 border-amber-500/50" : "bg-slate-900/40 border-slate-800 opacity-50"
                }`}
              >
                <MonsterSprite spriteKey={boss.spriteKey} state="idle" size={68} />
                <div className="font-bold text-sm text-white mt-1">{boss.name}</div>
                {trophy ? (
                  <div className="text-xs text-emerald-400 mt-0.5">
                    {trophy.wins} wins · {(trophy.bestTimeMs / 1000).toFixed(1)}s
                  </div>
                ) : (
                  <div className="text-xs text-slate-500 mt-0.5">Undefeated</div>
                )}
              </div>
            );
          })}
        </section>
      )}
    </div>
  );
}
