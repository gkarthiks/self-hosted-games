import { useEffect, useState } from "react";
import { api } from "./api";
import { Stage } from "./components/Stage";
import type { Level, PlayerStats, World, WorldID } from "./types";

export default function App() {
  const [playerId, setPlayerId] = useState(() => localStorage.getItem("munch_player") || "Karthik");
  const [editingName, setEditingName] = useState(false);
  const [nameInput, setNameInput] = useState(playerId);

  const [worlds, setWorlds] = useState<World[]>([]);
  const [selectedWorld, setSelectedWorld] = useState<World | null>(null);
  const [stats, setStats] = useState<PlayerStats | null>(null);
  const [activeLevel, setActiveLevel] = useState<{ level: Level; isDaily: boolean } | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    api.getWorlds().then((d) => setWorlds(d.worlds)).catch((e) => setError(e.message));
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
    localStorage.setItem("munch_player", clean);
    setPlayerId(clean);
    setEditingName(false);
  };

  const openLevel = (worldId: WorldID, levelNum: number) => {
    api
      .getLevel(worldId, levelNum)
      .then((level) => setActiveLevel({ level, isDaily: false }))
      .catch((e) => setError(e.message));
  };

  if (activeLevel) {
    const w = worlds.find((x) => x.id === activeLevel.level.worldId);
    const hasNext = !activeLevel.isDaily && w && activeLevel.level.levelNum < w.levelCount;

    return (
      <Stage
        level={activeLevel.level}
        isDaily={activeLevel.isDaily}
        playerId={playerId}
        onExit={(refresh) => {
          setActiveLevel(null);
          if (refresh) loadStats(playerId);
        }}
        onNextLevel={
          hasNext
            ? () => {
                loadStats(playerId);
                openLevel(activeLevel.level.worldId, activeLevel.level.levelNum + 1);
              }
            : undefined
        }
      />
    );
  }

  const clearMap = new Map(stats?.clears.map((c) => [`${c.worldId}:${c.levelNum}`, c.stars]) ?? []);

  return (
    <div className="min-h-dvh max-w-md mx-auto flex flex-col p-4 safe-top safe-bottom space-y-4">
      {/* Header */}
      <header className="flex items-center justify-between">
        <div>
          <h1 className="text-xl font-black tracking-tight text-white">MunchMath</h1>
          <div className="text-xs text-slate-400">
            {stats?.rank ?? "Sprout"} · {stats?.totalXp ?? 0} XP · ⭐ {stats?.totalStars ?? 0} · 🔥 {stats?.dailyStreak ?? 0}d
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
            onClick={() => {
              setNameInput(playerId);
              setEditingName(true);
            }}
            className="px-3 py-1.5 rounded-xl bg-slate-800 border border-slate-700 text-sm font-bold text-indigo-300"
          >
            👤 {playerId}
          </button>
        )}
      </header>

      {error && (
        <div className="p-3 rounded-xl bg-rose-950 border border-rose-700 text-rose-200 text-sm">{error}</div>
      )}

      {/* Daily Puzzle Banner */}
      <button
        onClick={() =>
          api
            .getDaily()
            .then((level) => setActiveLevel({ level, isDaily: true }))
            .catch((e) => setError(e.message))
        }
        className="w-full p-4 rounded-2xl bg-gradient-to-r from-amber-500/20 to-orange-500/20 border border-amber-500/40 text-left flex items-center justify-between active:scale-[0.98] transition"
      >
        <div>
          <div className="font-extrabold text-amber-300">📅 Today's Daily Puzzle</div>
          <div className="text-xs text-slate-300 mt-0.5">Bonus +15 XP · Keep your streak alive</div>
        </div>
        <span className="px-3 py-1.5 rounded-xl bg-amber-500 text-slate-950 font-black text-xs">PLAY</span>
      </button>

      {/* World Selector or Level Grid */}
      {selectedWorld ? (
        <section className="space-y-3">
          <div className="flex items-center justify-between">
            <button
              onClick={() => setSelectedWorld(null)}
              className="text-sm font-bold text-indigo-300"
            >
              ← All Worlds
            </button>
            <span className="text-sm font-extrabold text-white">{selectedWorld.name}</span>
          </div>

          <div className="grid grid-cols-5 gap-2.5">
            {Array.from({ length: selectedWorld.levelCount }, (_, i) => i + 1).map((num) => {
              const stars = clearMap.get(`${selectedWorld.id}:${num}`) ?? 0;
              return (
                <button
                  key={num}
                  onClick={() => openLevel(selectedWorld.id, num)}
                  className={`aspect-square rounded-2xl border flex flex-col items-center justify-center font-black transition active:scale-95 ${
                    stars > 0
                      ? "bg-slate-800 border-emerald-500/60 text-white"
                      : "bg-slate-900 border-slate-700 text-slate-200"
                  }`}
                >
                  <span className="text-lg">{num}</span>
                  <span className="text-[10px] mt-0.5">{stars > 0 ? "⭐".repeat(stars) : "·"}</span>
                </button>
              );
            })}
          </div>
        </section>
      ) : (
        <section className="space-y-3">
          {worlds.map((w) => (
            <button
              key={w.id}
              onClick={() => setSelectedWorld(w)}
              className="w-full p-4 rounded-2xl bg-slate-900 border border-slate-800 hover:border-slate-600 text-left transition active:scale-[0.98]"
            >
              <div className="flex items-center justify-between">
                <div>
                  <h2 className="font-extrabold text-white">{w.name}</h2>
                  <div className="text-xs font-semibold" style={{ color: w.themeColor }}>
                    {w.subtitle}
                  </div>
                </div>
                <span className="px-2.5 py-1 rounded-lg bg-slate-800 border border-slate-700 text-xs font-bold text-slate-300">
                  {w.levelCount} Levels
                </span>
              </div>
              <p className="text-xs text-slate-400 mt-2">{w.description}</p>
            </button>
          ))}
        </section>
      )}
    </div>
  );
}
