import { useEffect, useMemo, useRef, useState } from "react";
import { api } from "./api";
import { ProfileGate } from "./components/ProfileGate";
import { sfx, speak } from "./sound";
import type { Cabinet, CabinetInfo, GamePayload, Grade, LeaderboardEntry, PlayerStats, Profile } from "./types";

const GRADE_LABEL: Record<Grade, string> = { prek: "Pre-K", k: "K", "1": "1", "2": "2", "3": "3", "4": "4", "5": "5" };

export default function App() {
  const [profile, setProfile] = useState<Profile | null>(null);
  const [booting, setBooting] = useState(true);
  const [cabinets, setCabinets] = useState<CabinetInfo[]>([]);
  const [grade, setGrade] = useState<Grade>("prek");
  const [stats, setStats] = useState<PlayerStats | null>(null);
  const [game, setGame] = useState<GamePayload | null>(null);
  const [board, setBoard] = useState<{ cab: Cabinet; entries: LeaderboardEntry[] } | null>(null);
  const [error, setError] = useState("");

  useEffect(() => {
    api.me().then(setProfile).catch(() => setProfile(null)).finally(() => setBooting(false));
    api.getCatalog().then((d) => setCabinets(d.cabinets)).catch((e) => setError(e.message));
  }, []);

  const refreshStats = () => { api.getStats().then(setStats).catch(() => {}); };
  useEffect(() => { if (profile) refreshStats(); }, [profile]);

  if (booting) return <div className="min-h-dvh flex items-center justify-center text-slate-400">Loading…</div>;
  if (!profile) return <ProfileGate onAuthenticated={setProfile} />;

  if (game) {
    return (
      <CabinetPlayer
        game={game}
        onExit={(reload) => { setGame(null); if (reload) refreshStats(); }}
      />
    );
  }

  const bestMap = new Map(stats?.highScores.map((h) => [`${h.grade}:${h.cabinet}`, h.bestScore]) ?? []);

  return (
    <div className="min-h-dvh max-w-md mx-auto flex flex-col p-4 safe-top safe-bottom space-y-4">
      <header className="flex items-center justify-between gap-2">
        <div className="flex items-center gap-2.5">
          <div className="h-10 w-10 rounded-full flex items-center justify-center font-bold text-white" style={{ backgroundColor: profile.avatar_color }}>
            {profile.name[0]?.toUpperCase()}
          </div>
          <div>
            <h1 className="text-base font-black text-white leading-tight">GradeArcade · <span className="text-violet-300">{profile.name}</span></h1>
            <div className="text-xs text-slate-300">🏆 {stats?.totalScore ?? 0} pts · 🎮 {stats?.totalPlays ?? 0} plays · 🔥 {stats?.streakDays ?? 0}d</div>
          </div>
        </div>
        <div className="flex items-center gap-1.5 shrink-0">
          <a href="/" className="px-2.5 py-1.5 rounded-xl bg-slate-900 border border-slate-700 text-xs font-bold text-slate-200 hover:text-white">← Portal</a>
          <button onClick={async () => { await api.logout(); setProfile(null); setStats(null); }} className="px-2.5 py-1.5 rounded-xl bg-slate-900 border border-slate-700 text-xs font-bold text-slate-300">Switch</button>
        </div>
      </header>

      {error && <div className="p-3 rounded-xl bg-rose-950 border border-rose-700 text-rose-200 text-sm">{error}</div>}

      {/* Grade Pills */}
      <div className="grid grid-cols-7 gap-1">
        {(["prek", "k", "1", "2", "3", "4", "5"] as Grade[]).map((g) => (
          <button
            key={g}
            onClick={() => { setGrade(g); setBoard(null); sfx.pop(); }}
            className={`py-2.5 rounded-xl text-[11px] font-black border transition ${
              grade === g ? "bg-violet-500 border-violet-300 text-white shadow-lg" : "bg-slate-900/90 border-slate-800 text-slate-300"
            }`}
          >
            {GRADE_LABEL[g]}
          </button>
        ))}
      </div>

      {/* Arcade Cabinets Grid */}
      <section className="grid grid-cols-2 gap-3">
        {cabinets.map((cab) => {
          const best = bestMap.get(`${grade}:${cab.id}`) ?? 0;
          return (
            <div key={cab.id} className="rounded-3xl bg-slate-900/90 border-2 p-4 flex flex-col justify-between gap-3" style={{ borderColor: `${cab.color}66` }}>
              <button onClick={() => api.play(grade, cab.id).then(setGame).catch((e) => setError(e.message))} className="text-left space-y-1.5 active:scale-95 transition">
                <div className="text-4xl">{cab.emoji}</div>
                <div className="font-black text-white leading-tight">{cab.title}</div>
                <div className="text-[11px] text-slate-400 leading-snug">{cab.description}</div>
              </button>
              <div className="flex items-center justify-between pt-2 border-t border-slate-800">
                <span className="text-[11px] font-bold text-amber-300">Best: {best}</span>
                <button
                  onClick={() => api.getLeaderboard(grade, cab.id).then((d) => setBoard({ cab: cab.id, entries: d.entries })).catch(() => {})}
                  className="text-[11px] font-bold text-violet-300 hover:text-white"
                >
                  🏆 Top
                </button>
              </div>
            </div>
          );
        })}
      </section>

      {board && (
        <section className="rounded-2xl bg-slate-950/90 border border-violet-500/40 p-4 space-y-2">
          <div className="flex items-center justify-between">
            <h2 className="text-xs font-black uppercase text-violet-300">Leaderboard · {GRADE_LABEL[grade]} · {cabinets.find((c) => c.id === board.cab)?.title}</h2>
            <button onClick={() => setBoard(null)} className="text-xs text-slate-400">Close</button>
          </div>
          {board.entries.length === 0 ? (
            <p className="text-xs text-slate-500">No scores yet — claim #1!</p>
          ) : board.entries.map((e, i) => (
            <div key={`${e.playerId}-${i}`} className="flex justify-between text-sm border-t border-slate-800 pt-1.5">
              <span className="font-bold">#{i + 1} {e.playerName}</span>
              <span className="text-amber-300 font-mono font-bold">{e.bestScore}</span>
            </div>
          ))}
        </section>
      )}
    </div>
  );
}

function CabinetPlayer({ game, onExit }: { game: GamePayload; onExit: (reload: boolean) => void }) {
  const startRef = useRef(0);
  const [done, setDone] = useState<null | { score: number; isNewBest: boolean; xpEarned: number }>(null);
  useEffect(() => { startRef.current = Date.now(); }, []);

  async function finish(score: number) {
    sfx.win();
    const res = await api.complete({
      grade: game.grade,
      cabinet: game.cabinet,
      score,
      durationMs: Math.max(1000, Date.now() - startRef.current),
    }).catch(() => ({ isNewBest: false, xpEarned: 20 }));
    setDone({ score, ...res });
  }

  if (done) {
    return (
      <div className="min-h-dvh flex items-center justify-center p-5 safe-top safe-bottom">
        <div className="w-full max-w-sm rounded-3xl bg-slate-900 border-2 border-violet-500/50 p-6 text-center space-y-4">
          <div className="text-5xl">{done.isNewBest ? "🏆" : "🎮"}</div>
          <h2 className="text-2xl font-black text-white">{done.isNewBest ? "NEW HIGH SCORE!" : "Game Over!"}</h2>
          <div className="text-4xl font-mono font-black text-amber-300">{done.score}</div>
          <p className="text-xs text-violet-300 font-bold">+{done.xpEarned} XP saved</p>
          <button onClick={() => onExit(true)} className="w-full py-3.5 rounded-2xl bg-violet-500 text-white font-black">Back to Arcade</button>
        </div>
      </div>
    );
  }

  if (game.cabinet === "memory_match") return <MemoryMatch pairs={game.pairs ?? []} onBack={() => onExit(false)} onFinish={finish} />;
  if (game.cabinet === "word_scramble") return <WordScramble items={game.items ?? []} onBack={() => onExit(false)} onFinish={finish} />;
  return <QuizCabinet items={game.items ?? []} title={game.cabinet === "math_blast" ? "Math Blast" : "Pattern Pop"} onBack={() => onExit(false)} onFinish={finish} />;
}

function QuizCabinet({ items, title, onBack, onFinish }: { items: NonNullable<GamePayload["items"]>; title: string; onBack: () => void; onFinish: (score: number) => void }) {
  const [idx, setIdx] = useState(0);
  const [score, setScore] = useState(0);
  const [combo, setCombo] = useState(0);
  const [picked, setPicked] = useState<string | null>(null);
  const item = items[idx];

  function pick(c: string) {
    if (picked !== null) return;
    setPicked(c);
    const ok = c === item.answer;
    const nextCombo = ok ? combo + 1 : 0;
    const nextScore = ok ? score + 100 + nextCombo * 25 : score;
    setCombo(nextCombo);
    setScore(nextScore);
    if (ok) sfx.good(); else sfx.bad();

    window.setTimeout(() => {
      if (idx + 1 >= items.length) onFinish(nextScore);
      else { setIdx(idx + 1); setPicked(null); }
    }, 500);
  }

  return (
    <div className="min-h-dvh max-w-md mx-auto flex flex-col justify-between p-4 safe-top safe-bottom">
      <div className="flex items-center justify-between">
        <button onClick={onBack} className="px-3 py-1.5 rounded-xl bg-slate-900 border border-slate-700 text-xs font-bold">← Arcade</button>
        <div className="text-xs font-black text-violet-300">{title} · {idx + 1}/{items.length}</div>
        <div className="text-xs font-mono font-black text-amber-300">{score} pts</div>
      </div>
      <div className="rounded-3xl bg-slate-900/90 border-2 border-violet-500/40 p-8 text-center space-y-3 my-4">
        <div className="text-xs font-bold text-pink-300">{combo >= 2 ? `🔥 ${combo}x COMBO` : "Pick the right target!"}</div>
        <div className="text-4xl font-black text-white tracking-wide">{item.prompt}</div>
      </div>
      <div className="grid grid-cols-2 gap-3 pb-2">
        {(item.choices ?? []).map((c) => {
          const right = picked !== null && c === item.answer;
          const wrong = picked === c && c !== item.answer;
          return (
            <button key={c} onClick={() => pick(c)} className={`py-5 rounded-2xl border-2 text-2xl font-black transition active:scale-95 ${right ? "bg-emerald-500 border-emerald-200 text-slate-950" : wrong ? "bg-rose-500 border-rose-200 text-white" : "bg-slate-800 border-slate-600 text-white"}`}>
              {c}
            </button>
          );
        })}
      </div>
    </div>
  );
}

function WordScramble({ items, onBack, onFinish }: { items: NonNullable<GamePayload["items"]>; onBack: () => void; onFinish: (score: number) => void }) {
  const [idx, setIdx] = useState(0);
  const [score, setScore] = useState(0);
  const [built, setBuilt] = useState<number[]>([]);
  const [status, setStatus] = useState<"" | "ok" | "no">("");
  const item = items[idx];

  const letters = useMemo(() => {
    const arr = item.answer.split("").map((ch, i) => ({ ch, id: i }));
    for (let i = arr.length - 1; i > 0; i--) {
      const j = (i * 7 + idx * 3 + item.answer.length) % (i + 1);
      [arr[i], arr[j]] = [arr[j], arr[i]];
    }
    return arr;
  }, [item.answer, idx]);

  const currentWord = built.map((bi) => letters[bi].ch).join("");

  function tapTile(tileIdx: number) {
    if (status === "ok" || built.includes(tileIdx)) return;
    sfx.pop();
    const next = [...built, tileIdx];
    setBuilt(next);
    const word = next.map((bi) => letters[bi].ch).join("");
    if (word.length === item.answer.length) {
      if (word === item.answer) {
        sfx.good();
        setStatus("ok");
        const nextScore = score + 150;
        setScore(nextScore);
        window.setTimeout(() => {
          if (idx + 1 >= items.length) onFinish(nextScore);
          else { setIdx(idx + 1); setBuilt([]); setStatus(""); }
        }, 650);
      } else {
        sfx.bad();
        setStatus("no");
        window.setTimeout(() => { setBuilt([]); setStatus(""); }, 550);
      }
    }
  }

  return (
    <div className="min-h-dvh max-w-md mx-auto flex flex-col justify-between p-4 safe-top safe-bottom">
      <div className="flex items-center justify-between">
        <button onClick={onBack} className="px-3 py-1.5 rounded-xl bg-slate-900 border border-slate-700 text-xs font-bold">← Arcade</button>
        <div className="text-xs font-black text-pink-300">Word Scramble · {idx + 1}/{items.length}</div>
        <div className="text-xs font-mono font-black text-amber-300">{score}</div>
      </div>
      <div className="rounded-3xl bg-slate-900/90 border border-pink-500/40 p-6 text-center space-y-4">
        <div className="text-2xl font-bold text-white">{item.prompt}</div>
        <button onClick={() => speak(item.answer)} className="px-3 py-1 rounded-full bg-slate-800 text-xs font-bold text-pink-300">🔊 Hear Word</button>
        <div className={`min-h-14 flex items-center justify-center gap-1.5 rounded-2xl p-2 border-2 ${status === "ok" ? "border-emerald-400 bg-emerald-950/40" : status === "no" ? "border-rose-400 bg-rose-950/40" : "border-slate-700 bg-slate-950"}`}>
          {currentWord ? currentWord.split("").map((ch, i) => (
            <span key={i} className="h-11 w-10 rounded-xl bg-pink-500 text-white font-black text-2xl flex items-center justify-center">{ch}</span>
          )) : <span className="text-xs text-slate-500">Tap letters below to spell!</span>}
        </div>
      </div>
      <div className="space-y-3 pb-2">
        <div className="flex flex-wrap justify-center gap-2">
          {letters.map((l, i) => (
            <button key={l.id} disabled={built.includes(i)} onClick={() => tapTile(i)} className={`h-14 w-12 rounded-2xl font-black text-2xl border-2 transition ${built.includes(i) ? "opacity-25 bg-slate-900 border-slate-800" : "bg-slate-800 border-pink-400/50 text-white active:scale-95"}`}>
              {l.ch}
            </button>
          ))}
        </div>
        <button onClick={() => setBuilt((b) => b.slice(0, -1))} className="w-full py-3 rounded-xl bg-slate-800 text-xs font-bold text-slate-300">⌫ Undo Letter</button>
      </div>
    </div>
  );
}

function MemoryMatch({ pairs, onBack, onFinish }: { pairs: NonNullable<GamePayload["pairs"]>; onBack: () => void; onFinish: (score: number) => void }) {
  const cards = useMemo(() => {
    const raw: { id: number; pairId: number; label: string }[] = [];
    pairs.forEach((p, idx) => {
      raw.push({ id: idx * 2, pairId: idx, label: p.left });
      raw.push({ id: idx * 2 + 1, pairId: idx, label: p.right });
    });
    for (let i = raw.length - 1; i > 0; i--) {
      const j = (i * 5 + 3) % (i + 1);
      [raw[i], raw[j]] = [raw[j], raw[i]];
    }
    return raw;
  }, [pairs]);

  const [flipped, setFlipped] = useState<number[]>([]);
  const [matched, setMatched] = useState<number[]>([]);
  const [moves, setMoves] = useState(0);

  function flip(pos: number) {
    if (flipped.length === 2 || flipped.includes(pos) || matched.includes(cards[pos].pairId)) return;
    sfx.pop();
    const next = [...flipped, pos];
    setFlipped(next);
    if (next.length === 2) {
      setMoves((m) => m + 1);
      const [a, b] = next;
      if (cards[a].pairId === cards[b].pairId) {
        sfx.good();
        const nextMatched = [...matched, cards[a].pairId];
        setMatched(nextMatched);
        setFlipped([]);
        if (nextMatched.length === pairs.length) {
          onFinish(Math.max(150, 800 - moves * 25));
        }
      } else {
        sfx.bad();
        window.setTimeout(() => setFlipped([]), 700);
      }
    }
  }

  return (
    <div className="min-h-dvh max-w-md mx-auto flex flex-col justify-between p-4 safe-top safe-bottom">
      <div className="flex items-center justify-between">
        <button onClick={onBack} className="px-3 py-1.5 rounded-xl bg-slate-900 border border-slate-700 text-xs font-bold">← Arcade</button>
        <div className="text-xs font-black text-cyan-300">Memory Match · {matched.length}/{pairs.length}</div>
        <div className="text-xs font-bold text-amber-300">Moves: {moves}</div>
      </div>
      <div className="grid grid-cols-3 gap-2.5 my-auto">
        {cards.map((c, pos) => {
          const open = flipped.includes(pos) || matched.includes(c.pairId);
          return (
            <button key={c.id} onClick={() => flip(pos)} className={`h-24 rounded-2xl border-2 font-black text-lg transition active:scale-95 ${matched.includes(c.pairId) ? "bg-emerald-600/30 border-emerald-400 text-emerald-100" : open ? "bg-cyan-500/20 border-cyan-300 text-white" : "bg-slate-900 border-slate-700 text-violet-400 text-2xl"}`}>
              {open ? c.label : "?"}
            </button>
          );
        })}
      </div>
      <div className="text-center text-xs text-slate-400">Match each pair to clear the board!</div>
    </div>
  );
}
