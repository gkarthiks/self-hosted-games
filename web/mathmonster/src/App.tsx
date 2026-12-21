import { useEffect, useState } from "react";
import { api } from "./api";
import { BattleScreen } from "./components/BattleScreen";
import { MonsterSprite } from "./components/MonsterSprite";
import type { Battle, Boss, PlayerStats, Realm, Topic } from "./types";

type Tab = "realms" | "arena" | "duel" | "trophies";

const TOPICS: Topic[] = ["all", "addition", "subtraction", "multiplication", "division", "fractions", "decimals", "algebra"];

export default function App() {
  const [playerId, setPlayerId] = useState(() => localStorage.getItem("mm_player") || "Karthik");
  const [editingName, setEditingName] = useState(false);
  const [nameInput, setNameInput] = useState(playerId);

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
    api.getRealms().then((data) => {
      setRealms(data.realms);
      setBosses(data.bosses);
    }).catch((e) => setError(e.message));
  }, []);

  const loadStats = (pid: string) => {
    api.getPlayerStats(pid).then(setStats).catch(() => {});
  };

  useEffect(() => {
    loadStats(playerId);
  }, [playerId]);

  const savePlayer = () => {
    const clean = nameInput.trim();
    if (!clean) return;
    localStorage.setItem("mm_player", clean);
    setPlayerId(clean);
    setEditingName(false);
  };

  if (activeBattle) {
    return (
      <BattleScreen
        battle={activeBattle}
        playerId={playerId}
        onExit={(refresh) => {
          setActiveBattle(null);
          if (refresh) loadStats(playerId);
        }}
      />
    );
  }

  const trophyMap = new Map(stats?.trophies.map((t) => [t.bossId, t]) ?? []);

  return (
    <div className="min-h-dvh max-w-md mx-auto flex flex-col p-4 safe-top safe-bottom space-y-4">
      {/* Header */}
      <header className="flex items-center justify-between">
        <div>
          <h1 className="text-xl font-black tracking-tight text-white">Math Monster</h1>
          <div className="text-xs text-slate-400">
            {stats?.rank ?? "Math Apprentice"} · {stats?.totalXp ?? 0} XP · 🔥 {stats?.dailyStreak ?? 0}d
          </div>
        </div>

        {editingName ? (
          <div className="flex gap-1.5">
            <input
              value={nameInput}
              onChange={(e) => setNameInput(e.target.value)}
              onKeyDown={(e) => e.key === "Enter" && savePlayer()}
              className="w-24 px-2 py-1 rounded-lg bg-slate-800 border border-slate-600 text-sm text-white"
              autoFocus
            />
            <button onClick={savePlayer} className="px-2.5 py-1 rounded-lg bg-indigo-500 text-xs font-bold text-white">
              OK
            </button>
          </div>
        ) : (
          <button
            onClick={() => { setNameInput(playerId); setEditingName(true); }}
            className="px-3 py-1.5 rounded-xl bg-slate-800 border border-slate-700 text-sm font-bold text-indigo-300"
          >
            👤 {playerId}
          </button>
        )}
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
