import { useEffect, useState } from "react";
import { api } from "./api";
import { ProfileGate } from "./components/ProfileGate";
import { sfx, speak } from "./sound";
import type { CabinItem, Island, Lesson, Pet, PlayerStats, Profile } from "./types";

export default function App() {
  const [profile, setProfile] = useState<Profile | null>(null);
  const [booting, setBooting] = useState(true);
  const [tab, setTab] = useState<"map" | "pets" | "cabin">("map");
  const [islands, setIslands] = useState<Island[]>([]);
  const [pets, setPets] = useState<Pet[]>([]);
  const [cabinItems, setCabinItems] = useState<CabinItem[]>([]);
  const [stats, setStats] = useState<PlayerStats | null>(null);
  const [activeLesson, setActiveLesson] = useState<Lesson | null>(null);
  const [error, setError] = useState("");

  useEffect(() => {
    api.me().then(setProfile).catch(() => setProfile(null)).finally(() => setBooting(false));
    api.getMap().then((d) => { setIslands(d.islands); setPets(d.pets); setCabinItems(d.cabinItems); }).catch((e) => setError(e.message));
  }, []);

  const refreshStats = () => { api.getStats().then(setStats).catch(() => {}); };
  useEffect(() => { if (profile) refreshStats(); }, [profile]);

  if (booting) return <div className="min-h-dvh flex items-center justify-center text-slate-400">Loading…</div>;
  if (!profile) return <ProfileGate onAuthenticated={setProfile} />;

  if (activeLesson) {
    return <LessonRunner lesson={activeLesson} onExit={(reload) => { setActiveLesson(null); if (reload) refreshStats(); }} />;
  }

  const clearMap = new Map(stats?.clears.map((c) => [c.lessonId, c.stars]) ?? []);
  const ownedPets = new Set(stats?.pets ?? []);
  const ownedCabin = new Set(stats?.cabinItems ?? []);

  return (
    <div className="min-h-dvh max-w-md mx-auto flex flex-col p-4 safe-top safe-bottom space-y-4">
      <header className="flex items-center justify-between gap-2">
        <div className="flex items-center gap-2.5">
          <div className="h-10 w-10 rounded-full flex items-center justify-center text-xl shadow" style={{ backgroundColor: profile.avatar_color }}>
            🥚
          </div>
          <div>
            <h1 className="text-base font-black text-white leading-tight">HatchIsland · <span className="text-amber-300">{profile.name}</span></h1>
            <div className="text-xs text-slate-300">🥚 {stats?.goldenEggs ?? 0} eggs · ⭐ {stats?.totalStars ?? 0} · 🐾 {ownedPets.size}/{pets.length} · 🔥 {stats?.streakDays ?? 0}d</div>
          </div>
        </div>
        <div className="flex items-center gap-1.5 shrink-0">
          <a href="/" className="px-2.5 py-1.5 rounded-xl bg-slate-900 border border-slate-700 text-xs font-bold text-slate-200 hover:text-white">← Portal</a>
          <button onClick={async () => { await api.logout(); setProfile(null); setStats(null); }} className="px-2.5 py-1.5 rounded-xl bg-slate-900 border border-slate-700 text-xs font-bold text-slate-300">Switch</button>
        </div>
      </header>

      {error && <div className="p-3 rounded-xl bg-rose-950 border border-rose-700 text-rose-200 text-sm">{error}</div>}

      <nav className="grid grid-cols-3 gap-1.5 p-1 rounded-2xl bg-slate-900/90 border border-slate-800">
        <button onClick={() => setTab("map")} className={`py-2 rounded-xl text-xs font-black ${tab === "map" ? "bg-amber-400 text-slate-950" : "text-slate-300"}`}>🗺️ Islands</button>
        <button onClick={() => setTab("pets")} className={`py-2 rounded-xl text-xs font-black ${tab === "pets" ? "bg-amber-400 text-slate-950" : "text-slate-300"}`}>🥚 Hatchery</button>
        <button onClick={() => setTab("cabin")} className={`py-2 rounded-xl text-xs font-black ${tab === "cabin" ? "bg-amber-400 text-slate-950" : "text-slate-300"}`}>🏡 My Cabin</button>
      </nav>

      {tab === "map" && (
        <section className="space-y-3">
          {islands.map((isl) => (
            <div key={isl.grade} className="rounded-3xl bg-slate-900/90 border-2 p-4 space-y-3" style={{ borderColor: `${isl.color}55` }}>
              <div className="flex items-center justify-between">
                <div className="font-black text-white flex items-center gap-2"><span className="text-xl">{isl.emoji}</span> {isl.name}</div>
                <span className="h-3 w-3 rounded-full" style={{ backgroundColor: isl.color }} />
              </div>
              <div className="grid grid-cols-3 gap-2">
                {isl.lessons.map((l) => {
                  const stars = clearMap.get(l.id) ?? 0;
                  return (
                    <button
                      key={l.id}
                      onClick={() => { sfx.pop(); setActiveLesson(l); }}
                      className={`p-2.5 rounded-2xl border-2 text-center transition active:scale-95 ${stars > 0 ? "bg-emerald-950/60 border-emerald-400/60" : "bg-slate-800/90 border-slate-700 hover:border-amber-400/60"}`}
                    >
                      <div className="text-2xl">{l.emoji}</div>
                      <div className="text-[11px] font-bold text-white leading-tight mt-1">{l.title}</div>
                      <div className="text-[10px] mt-1">{stars > 0 ? "⭐".repeat(stars) : `🥚 +${l.eggsReward}`}</div>
                    </button>
                  );
                })}
              </div>
            </div>
          ))}
        </section>
      )}

      {tab === "pets" && (
        <section className="grid grid-cols-2 gap-3">
          {pets.map((p) => {
            const owned = ownedPets.has(p.id);
            return (
              <button
                key={p.id}
                onClick={async () => {
                  if (owned) return;
                  try { await api.hatchPet(p.id); sfx.win(); refreshStats(); setError(""); }
                  catch (e) { setError((e as Error).message); sfx.bad(); }
                }}
                className={`p-4 rounded-3xl border-2 text-center space-y-1.5 transition active:scale-95 ${owned ? "bg-emerald-950/50 border-emerald-400/60" : "bg-slate-900 border-slate-700"}`}
              >
                <div className={`text-5xl ${owned ? "" : "anim-wobble"}`}>{owned ? p.emoji : "🥚"}</div>
                <div className="font-black text-sm text-white">{owned ? p.name : `${p.rarity} Egg`}</div>
                <div className="text-xs font-bold">{owned ? <span className="text-emerald-300">Hatched! ✓</span> : <span className="text-amber-300">Hatch · 🥚 {p.cost}</span>}</div>
              </button>
            );
          })}
        </section>
      )}

      {tab === "cabin" && (
        <section className="space-y-4">
          {/* Interactive Cozy Cabin Display */}
          <div className="rounded-3xl bg-gradient-to-b from-amber-950/80 to-slate-900 border-2 border-amber-500/40 p-5 min-h-[160px] flex flex-col justify-between">
            <div className="text-xs font-black text-amber-300">🏡 {profile.name}'s Island Cabin</div>
            <div className="flex flex-wrap justify-center gap-3 py-4 text-4xl">
              {ownedCabin.size === 0 ? (
                <span className="text-xs text-slate-400">Unlock items below to decorate your cabin!</span>
              ) : (
                cabinItems.filter((i) => ownedCabin.has(i.id)).map((i) => <span key={i.id} title={i.name}>{i.emoji}</span>)
              )}
            </div>
            <div className="flex flex-wrap justify-center gap-2 text-2xl border-t border-amber-500/20 pt-2">
              {pets.filter((p) => ownedPets.has(p.id)).map((p) => <span key={p.id} title={p.name}>{p.emoji}</span>)}
            </div>
          </div>

          <div className="grid grid-cols-2 gap-2.5">
            {cabinItems.map((it) => {
              const owned = ownedCabin.has(it.id);
              return (
                <button
                  key={it.id}
                  onClick={async () => {
                    if (owned) return;
                    try { await api.buyCabin(it.id); sfx.good(); refreshStats(); setError(""); }
                    catch (e) { setError((e as Error).message); sfx.bad(); }
                  }}
                  className={`p-3 rounded-2xl border flex items-center gap-3 text-left transition active:scale-95 ${owned ? "bg-emerald-950/40 border-emerald-500/40" : "bg-slate-900 border-slate-700"}`}
                >
                  <span className="text-3xl">{it.emoji}</span>
                  <div>
                    <div className="text-xs font-black text-white">{it.name}</div>
                    <div className="text-[11px] font-bold">{owned ? <span className="text-emerald-300">Placed ✓</span> : <span className="text-amber-300">🥚 {it.cost}</span>}</div>
                  </div>
                </button>
              );
            })}
          </div>
        </section>
      )}
    </div>
  );
}

function LessonRunner({ lesson, onExit }: { lesson: Lesson; onExit: (reload: boolean) => void }) {
  const [idx, setIdx] = useState(0);
  const [correct, setCorrect] = useState(0);
  const [picked, setPicked] = useState<string | null>(null);
  const [done, setDone] = useState<null | { eggsEarned: number; xpEarned: number; stars: number }>(null);
  const ch = lesson.challenges[idx];

  useEffect(() => { if (ch?.speak) speak(ch.speak); }, [ch]);

  function pick(c: string) {
    if (picked !== null) return;
    setPicked(c);
    const ok = c === ch.answer;
    const nextCorrect = correct + (ok ? 1 : 0);
    setCorrect(nextCorrect);
    if (ok) sfx.good(); else sfx.bad();

    window.setTimeout(async () => {
      if (idx + 1 >= lesson.challenges.length) {
        const stars = nextCorrect === lesson.challenges.length ? 3 : nextCorrect >= Math.ceil(lesson.challenges.length / 2) ? 2 : 1;
        sfx.win();
        const res = await api.completeLesson(lesson.id, stars).catch(() => ({ eggsEarned: lesson.eggsReward, xpEarned: stars * 20 }));
        setDone({ ...res, stars });
      } else {
        setIdx(idx + 1);
        setPicked(null);
      }
    }, 550);
  }

  if (done) {
    return (
      <div className="min-h-dvh flex items-center justify-center p-5 safe-top safe-bottom">
        <div className="w-full max-w-sm rounded-3xl bg-slate-900 border-2 border-amber-400/50 p-6 text-center space-y-4">
          <div className="text-5xl">{"⭐".repeat(done.stars)}</div>
          <h2 className="text-2xl font-black text-amber-300">Island Node Cleared!</h2>
          <p className="text-sm text-slate-300">+🥚 {done.eggsEarned} Golden Eggs · +{done.xpEarned} XP</p>
          <button onClick={() => onExit(true)} className="w-full py-3.5 rounded-2xl bg-amber-400 text-slate-950 font-black">Back to Map</button>
        </div>
      </div>
    );
  }

  return (
    <div className="min-h-dvh max-w-md mx-auto flex flex-col justify-between p-4 safe-top safe-bottom">
      <div className="flex items-center justify-between">
        <button onClick={() => onExit(false)} className="px-3 py-1.5 rounded-xl bg-slate-900 border border-slate-700 text-xs font-bold">← Map</button>
        <div className="text-xs font-black text-amber-300">{lesson.title} · {idx + 1}/{lesson.challenges.length}</div>
        <button onClick={() => speak(ch.speak || ch.prompt)} className="px-3 py-1.5 rounded-xl bg-slate-800 text-xs font-bold text-amber-200">🔊</button>
      </div>
      <div className="rounded-3xl bg-slate-900/90 border border-amber-500/30 p-7 text-center space-y-3 my-4">
        {ch.visual && <div className="text-5xl">{ch.visual}</div>}
        <div className="text-2xl font-black text-white leading-snug">{ch.prompt}</div>
      </div>
      <div className="grid gap-2.5 pb-2">
        {ch.choices.map((c) => {
          const right = picked !== null && c === ch.answer;
          const wrong = picked === c && c !== ch.answer;
          return (
            <button key={c} onClick={() => pick(c)} className={`py-4 rounded-2xl border-2 text-lg font-black transition active:scale-95 ${right ? "bg-emerald-500 border-emerald-200 text-slate-950" : wrong ? "bg-rose-500 border-rose-200 text-white" : "bg-slate-800 border-slate-600 text-white"}`}>
              {c}
            </button>
          );
        })}
      </div>
    </div>
  );
}
