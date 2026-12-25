import { useEffect, useRef, useState } from "react";
import { api } from "./api";
import { ProfileGate } from "./components/ProfileGate";
import { sfx, speak } from "./sound";
import type { Book, BookSummary, Grade, HopperRound, PlayerStats, Profile, Subject } from "./types";

const GRADE_LABEL: Record<Grade, string> = { prek: "Pre-K", k: "K", "1": "Gr 1", "2": "Gr 2", "3": "Gr 3", "4": "Gr 4", "5": "Gr 5" };

export default function App() {
  const [profile, setProfile] = useState<Profile | null>(null);
  const [booting, setBooting] = useState(true);
  const [tab, setTab] = useState<"arcade" | "books">("arcade");
  const [grade, setGrade] = useState<Grade>("prek");
  const [subject, setSubject] = useState<Subject>("math");
  const [books, setBooks] = useState<BookSummary[]>([]);
  const [stats, setStats] = useState<PlayerStats | null>(null);
  const [openBook, setOpenBook] = useState<Book | null>(null);
  const [hopper, setHopper] = useState<HopperRound[] | null>(null);
  const [error, setError] = useState("");

  useEffect(() => {
    api.me().then(setProfile).catch(() => setProfile(null)).finally(() => setBooting(false));
    api.getCatalog().then((d) => setBooks(d.books)).catch((e) => setError(e.message));
  }, []);

  const refreshStats = () => { api.getStats().then(setStats).catch(() => {}); };
  useEffect(() => { if (profile) refreshStats(); }, [profile]);

  if (booting) return <div className="min-h-dvh flex items-center justify-center text-slate-400">Loading…</div>;
  if (!profile) return <ProfileGate onAuthenticated={setProfile} />;

  if (openBook) {
    return <ComicReader book={openBook} onExit={(reload) => { setOpenBook(null); if (reload) refreshStats(); }} />;
  }
  if (hopper) {
    return <SkyHopper grade={grade} subject={subject} rounds={hopper} onExit={(reload) => { setHopper(null); if (reload) refreshStats(); }} />;
  }

  const readSet = new Set(stats?.bookReads.map((b) => b.bookId) ?? []);

  return (
    <div className="min-h-dvh max-w-md mx-auto flex flex-col p-4 safe-top safe-bottom space-y-4">
      <header className="flex items-center justify-between gap-2">
        <div className="flex items-center gap-2.5">
          <div className="h-10 w-10 rounded-full flex items-center justify-center font-bold text-white" style={{ backgroundColor: profile.avatar_color }}>
            {profile.name[0]?.toUpperCase()}
          </div>
          <div>
            <h1 className="text-base font-black text-white leading-tight">BookBounce · <span className="text-sky-300">{profile.name}</span></h1>
            <div className="text-xs text-slate-300">📚 {stats?.booksRead ?? 0} read · 🚀 Best {stats?.arcadeBest ?? 0} · 🔥 {stats?.streakDays ?? 0}d</div>
          </div>
        </div>
        <div className="flex items-center gap-1.5 shrink-0">
          <a href="/" className="px-2.5 py-1.5 rounded-xl bg-slate-900 border border-slate-700 text-xs font-bold text-slate-200 hover:text-white">← Portal</a>
          <button onClick={async () => { await api.logout(); setProfile(null); setStats(null); }} className="px-2.5 py-1.5 rounded-xl bg-slate-900 border border-slate-700 text-xs font-bold text-slate-300">Switch</button>
        </div>
      </header>

      {error && <div className="p-3 rounded-xl bg-rose-950 border border-rose-700 text-rose-200 text-sm">{error}</div>}

      <nav className="grid grid-cols-2 gap-1.5 p-1 rounded-2xl bg-slate-900/90 border border-slate-800">
        <button onClick={() => setTab("arcade")} className={`py-2.5 rounded-xl text-xs font-black ${tab === "arcade" ? "bg-sky-500 text-slate-950" : "text-slate-300"}`}>🚀 Sky Hopper Arcade</button>
        <button onClick={() => setTab("books")} className={`py-2.5 rounded-xl text-xs font-black ${tab === "books" ? "bg-lime-400 text-slate-950" : "text-slate-300"}`}>📚 Mini-Books & Comics</button>
      </nav>

      {tab === "arcade" ? (
        <section className="rounded-3xl bg-slate-900/90 border border-sky-500/30 p-5 space-y-4">
          <div className="text-center space-y-1">
            <div className="text-4xl">🦘☁️</div>
            <h2 className="text-xl font-black text-white">Sky Hopper Catcher</h2>
            <p className="text-xs text-slate-400">Move across 3 sky lanes to catch the falling answer &amp; dodge wrong clouds!</p>
          </div>
          <div className="grid grid-cols-2 gap-2">
            <button onClick={() => setSubject("math")} className={`py-2.5 rounded-xl text-sm font-black border ${subject === "math" ? "bg-sky-500 border-sky-300 text-slate-950" : "bg-slate-800 border-slate-700"}`}>➕ Math</button>
            <button onClick={() => setSubject("english")} className={`py-2.5 rounded-xl text-sm font-black border ${subject === "english" ? "bg-lime-400 border-lime-200 text-slate-950" : "bg-slate-800 border-slate-700"}`}>📖 English</button>
          </div>
          <div className="grid grid-cols-4 gap-1.5">
            {(["prek", "k", "1", "2", "3", "4", "5"] as Grade[]).map((g) => (
              <button key={g} onClick={() => setGrade(g)} className={`py-2 rounded-xl text-xs font-black border ${grade === g ? "bg-amber-400 border-amber-200 text-slate-950" : "bg-slate-800 border-slate-700 text-slate-300"}`}>
                {GRADE_LABEL[g]}
              </button>
            ))}
          </div>
          <button
            onClick={() => api.getHopper(grade, subject).then((d) => setHopper(d.rounds)).catch((e) => setError(e.message))}
            className="w-full py-4 rounded-2xl bg-sky-500 hover:bg-sky-400 text-slate-950 font-black text-lg shadow-lg"
          >
            Launch Run!
          </button>
        </section>
      ) : (
        <section className="space-y-3">
          {books.map((b) => (
            <button
              key={b.id}
              onClick={() => api.getBook(b.id).then(setOpenBook).catch((e) => setError(e.message))}
              className="w-full p-4 rounded-3xl border-2 text-left flex items-center gap-3.5 transition active:scale-[0.98]"
              style={{ backgroundColor: `${b.coverBg}22`, borderColor: `${b.coverBg}66` }}
            >
              <div className="h-16 w-14 rounded-2xl flex items-center justify-center text-3xl shadow" style={{ backgroundColor: b.coverBg }}>{b.emoji}</div>
              <div className="flex-1">
                <div className="flex items-center justify-between">
                  <span className="text-[11px] font-black uppercase text-amber-300">{GRADE_LABEL[b.grade]} · {b.genre}</span>
                  {readSet.has(b.id) && <span className="text-xs font-bold text-lime-300">✓ Read</span>}
                </div>
                <div className="font-black text-lg text-white leading-tight">{b.title}</div>
                <div className="text-xs text-slate-300">{b.panelCount} comic panels + quiz</div>
              </div>
            </button>
          ))}
        </section>
      )}
    </div>
  );
}

function SkyHopper({ grade, subject, rounds, onExit }: { grade: Grade; subject: Subject; rounds: HopperRound[]; onExit: (reload: boolean) => void }) {
  const [idx, setIdx] = useState(0);
  const [lane, setLane] = useState(1);
  const [dropY, setDropY] = useState(0);
  const [score, setScore] = useState(0);
  const [caught, setCaught] = useState(0);
  const [lives, setLives] = useState(3);
  const [flash, setFlash] = useState<"" | "hit" | "miss">("");
  const [done, setDone] = useState<null | { isNewBest: boolean; xpEarned: number }>(null);
  const startRef = useRef(0);

  useEffect(() => { startRef.current = Date.now(); }, []);

  // Keyboard lane controls
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "ArrowLeft") setLane((l) => Math.max(0, l - 1));
      if (e.key === "ArrowRight") setLane((l) => Math.min(2, l + 1));
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, []);

  const round = rounds[idx];

  useEffect(() => {
    if (done || !round) return;
    const iv = window.setInterval(() => {
      setDropY((y) => {
        if (y >= 88) {
          const picked = round.lanes[lane];
          const ok = picked === round.answer;
          const nextScore = ok ? score + 100 : score;
          const nextCaught = ok ? caught + 1 : caught;
          const nextLives = ok ? lives : lives - 1;
          if (ok) { sfx.good(); setFlash("hit"); } else { sfx.bad(); setFlash("miss"); }
          setScore(nextScore);
          setCaught(nextCaught);
          setLives(nextLives);
          window.setTimeout(() => setFlash(""), 260);
          if (nextLives <= 0 || idx + 1 >= rounds.length) {
            sfx.win();
            api.completeArcade({
              grade, subject, score: nextScore, caught: nextCaught,
              durationMs: Math.max(1000, Date.now() - startRef.current),
            }).then(setDone).catch(() => setDone({ isNewBest: false, xpEarned: 20 }));
          } else {
            setIdx((i) => i + 1);
          }
          return 0;
        }
        return y + 3.2;
      });
    }, 100);
    return () => window.clearInterval(iv);
  }, [done, round, lane, score, caught, lives, idx, rounds.length, grade, subject]);

  if (done) {
    return (
      <div className="min-h-dvh flex items-center justify-center p-5 safe-top safe-bottom">
        <div className="w-full max-w-sm rounded-3xl bg-slate-900 border-2 border-sky-400/50 p-6 text-center space-y-4">
          <div className="text-5xl">{done.isNewBest ? "🏆" : "🦘"}</div>
          <h2 className="text-2xl font-black text-white">{done.isNewBest ? "New Best Run!" : "Run Complete!"}</h2>
          <div className="text-4xl font-mono font-black text-lime-300">{score}</div>
          <p className="text-xs text-slate-300">Caught {caught}/{rounds.length} · +{done.xpEarned} XP</p>
          <button onClick={() => onExit(true)} className="w-full py-3.5 rounded-2xl bg-sky-500 text-slate-950 font-black">Back to BookBounce</button>
        </div>
      </div>
    );
  }

  return (
    <div className="min-h-dvh max-w-md mx-auto flex flex-col justify-between p-4 safe-top safe-bottom gap-3">
      <div className="flex items-center justify-between">
        <button onClick={() => onExit(false)} className="px-3 py-1.5 rounded-xl bg-slate-900 border border-slate-700 text-xs font-bold">← Exit</button>
        <div className="text-xs font-black text-amber-300">{"❤️".repeat(Math.max(0, lives))}</div>
        <div className="text-xs font-mono font-black text-lime-300">{score} pts</div>
      </div>

      <div className="rounded-2xl bg-slate-900 border border-sky-400/40 p-3 text-center">
        <div className="text-[11px] text-sky-300 font-bold uppercase">Catch {idx + 1}/{rounds.length}</div>
        <div className="text-3xl font-black text-white">{round.prompt}</div>
      </div>

      {/* 3-Lane Sky Arena */}
      <div className={`relative flex-1 min-h-[340px] rounded-3xl overflow-hidden border-2 bg-slate-950 grid grid-cols-3 ${flash === "hit" ? "border-lime-400" : flash === "miss" ? "border-rose-500" : "border-slate-700"}`}>
        {[0, 1, 2].map((l) => (
          <button key={l} onClick={() => setLane(l)} className={`relative border-r last:border-r-0 border-slate-800/70 ${lane === l ? "bg-sky-500/10" : ""}`}>
            <div className="absolute inset-x-2 py-2.5 rounded-2xl bg-slate-800 border-2 border-amber-300 font-black text-base text-white shadow-lg" style={{ top: `${Math.min(76, dropY)}%` }}>
              {round.lanes[l]}
            </div>
            {lane === l && <div className="absolute bottom-3 inset-x-0 text-4xl">🦘</div>}
          </button>
        ))}
      </div>
      <div className="grid grid-cols-3 gap-2">
        {[0, 1, 2].map((l) => (
          <button key={l} onClick={() => setLane(l)} className={`py-3 rounded-xl text-xs font-black border ${lane === l ? "bg-sky-500 text-slate-950 border-sky-200" : "bg-slate-900 border-slate-700 text-slate-300"}`}>Lane {l + 1}</button>
        ))}
      </div>
    </div>
  );
}

function ComicReader({ book, onExit }: { book: Book; onExit: (reload: boolean) => void }) {
  const [page, setPage] = useState(0);
  const [quizIdx, setQuizIdx] = useState(0);
  const [quizScore, setQuizScore] = useState(0);
  const [done, setDone] = useState<null | { xpEarned: number }>(null);
  const inQuiz = page >= book.panels.length;

  const panel = book.panels[page];
  const q = book.quiz[quizIdx];

  useEffect(() => {
    if (!inQuiz && panel) speak(panel.caption);
  }, [inQuiz, panel]);

  function answer(choice: string) {
    const ok = choice === q.answer;
    const nextScore = quizScore + (ok ? 1 : 0);
    setQuizScore(nextScore);
    if (ok) sfx.good(); else sfx.bad();
    window.setTimeout(() => {
      if (quizIdx + 1 >= book.quiz.length) {
        sfx.win();
        api.completeBook(book.id, nextScore).then(setDone).catch(() => setDone({ xpEarned: 30 }));
      } else {
        setQuizIdx(quizIdx + 1);
      }
    }, 350);
  }

  if (done) {
    return (
      <div className="min-h-dvh flex items-center justify-center p-5 safe-top safe-bottom">
        <div className="w-full max-w-sm rounded-3xl bg-slate-900 border-2 border-lime-400/50 p-6 text-center space-y-4">
          <div className="text-5xl">🎉</div>
          <h2 className="text-2xl font-black text-lime-300">Book Finished!</h2>
          <p className="text-sm text-slate-300">Quiz: {quizScore}/{book.quiz.length} · +{done.xpEarned} XP</p>
          <button onClick={() => onExit(true)} className="w-full py-3.5 rounded-2xl bg-lime-400 text-slate-950 font-black">Back to Library</button>
        </div>
      </div>
    );
  }

  return (
    <div className="min-h-dvh max-w-md mx-auto flex flex-col justify-between p-4 safe-top safe-bottom">
      <div className="flex items-center justify-between">
        <button onClick={() => onExit(false)} className="px-3 py-1.5 rounded-xl bg-slate-900 border border-slate-700 text-xs font-bold">← Library</button>
        <div className="text-xs font-black text-amber-300">{book.title}</div>
        {!inQuiz && <button onClick={() => speak(panel.caption)} className="px-3 py-1.5 rounded-xl bg-sky-500/20 text-xs font-bold text-sky-200">🔊</button>}
      </div>

      {!inQuiz ? (
        <>
          <div className="rounded-3xl border-4 border-white/15 p-6 text-center space-y-5 shadow-2xl my-auto" style={{ backgroundColor: panel.bgColor }}>
            <div className="text-7xl py-4">{panel.sceneEmoji}</div>
            {panel.speech && <div className="inline-block px-4 py-2 rounded-2xl bg-white text-slate-950 font-black text-sm shadow">“{panel.speech}”</div>}
            <p className="text-lg font-bold text-white leading-relaxed">{panel.caption}</p>
          </div>
          <button onClick={() => setPage(page + 1)} className="w-full py-4 rounded-2xl bg-lime-400 text-slate-950 font-black text-lg">
            {page + 1 >= book.panels.length ? "Take Mini-Quiz →" : `Next Panel (${page + 1}/${book.panels.length}) →`}
          </button>
        </>
      ) : (
        <div className="my-auto space-y-4">
          <div className="rounded-3xl bg-slate-900 border border-lime-400/40 p-6 text-center space-y-2">
            <div className="text-xs font-bold text-lime-300">Quiz {quizIdx + 1}/{book.quiz.length}</div>
            <div className="text-2xl font-black text-white">{q.prompt}</div>
          </div>
          <div className="grid gap-2.5">
            {q.choices.map((c) => (
              <button key={c} onClick={() => answer(c)} className="py-4 rounded-2xl bg-slate-800 border-2 border-slate-600 font-black text-lg text-white active:scale-95 transition">
                {c}
              </button>
            ))}
          </div>
        </div>
      )}
    </div>
  );
}
