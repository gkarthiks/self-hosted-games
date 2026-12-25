import { useCallback, useEffect, useRef, useState } from 'react';
import { Eraser, Home, Lightbulb, LogOut, Pause, Pencil, Play, PlusCircle, Trophy, Undo2 } from 'lucide-react';
import { api } from './api';
import { LeaderboardModal } from './components/LeaderboardModal';
import { ProfileGate } from './components/ProfileGate';
import { SudokuBoard } from './components/SudokuBoard';
import { DIFFICULTIES_BY_SIZE, formatTime, type Difficulty, type GameSession, type GridSize, type Profile } from './types';

export default function App() {
  const [profile, setProfile] = useState<Profile | null>(null);
  const [booting, setBooting] = useState(true);

  // Game state
  const [session, setSession] = useState<GameSession | null>(null);
  const [selectedIdx, setSelectedIdx] = useState<number | null>(null);
  const [notesMode, setNotesMode] = useState(false);
  const [paused, setPaused] = useState(false);
  const [elapsed, setElapsed] = useState(0);
  const [hintCooldown, setHintCooldown] = useState(0);
  const [hintFlashIdx, setHintFlashIdx] = useState<number | null>(null);
  const [hintMessage, setHintMessage] = useState('');
  const [history, setHistory] = useState<number[][]>([]);

  // Modals & new game picker
  const [showNewGame, setShowNewGame] = useState(false);
  const [showRecords, setShowRecords] = useState(false);
  const [pickSize, setPickSize] = useState<GridSize>(9);
  const [pickDiff, setPickDiff] = useState<Difficulty>('medium');

  const sessionRef = useRef<GameSession | null>(null);
  const elapsedRef = useRef(0);
  sessionRef.current = session;
  elapsedRef.current = elapsed;

  // Boot: check existing session cookie + active game
  useEffect(() => {
    api.me()
      .then(async (p) => {
        setProfile(p);
        try {
          const active = await api.getActiveGame();
          hydrateSession(active);
        } catch {
          setShowNewGame(true);
        }
      })
      .catch(() => setProfile(null))
      .finally(() => setBooting(false));
  }, []);

  function hydrateSession(s: GameSession) {
    setSession(s);
    setElapsed(s.elapsed_seconds);
    setHintCooldown(s.hint_cooldown_seconds);
    setSelectedIdx(null);
    setHistory([]);
    setPaused(false);
    setHintMessage('');
    setShowNewGame(false);
  }

  // Persist progress to Go backend
  const syncProgress = useCallback(async (override?: GameSession) => {
    const s = override ?? sessionRef.current;
    if (!s || s.status !== 'in_progress') return;
    try {
      const res = await api.saveProgress(s.id, {
        current_grid: s.current_grid,
        notes: s.notes,
        elapsed_seconds: elapsedRef.current,
        mistakes_count: s.mistakes_count,
      });
      if (res.status === 'completed') {
        setSession((prev) => (prev ? { ...prev, status: 'completed', completed_at: res.completed_at } : prev));
      }
    } catch {
      // Silent retry on next tick/move
    }
  }, []);

  // Main 1-second clock + 30s hint cooldown countdown
  useEffect(() => {
    if (!session || session.status !== 'in_progress' || paused) return;
    const id = window.setInterval(() => {
      setElapsed((t) => t + 1);
      setHintCooldown((c) => (c > 0 ? c - 1 : 0));
    }, 1000);
    return () => window.clearInterval(id);
  }, [session?.id, session?.status, paused]);

  // Periodic auto-save every 10 seconds
  useEffect(() => {
    if (!session || session.status !== 'in_progress' || paused) return;
    const id = window.setInterval(() => void syncProgress(), 10_000);
    return () => window.clearInterval(id);
  }, [session?.id, session?.status, paused, syncProgress]);

  // Anti-cheat: auto-pause & hide board when switching apps or locking iPhone/iPad
  useEffect(() => {
    const onVisibility = () => {
      if (document.hidden && sessionRef.current?.status === 'in_progress') {
        setPaused(true);
        void syncProgress();
      }
    };
    document.addEventListener('visibilitychange', onVisibility);
    window.addEventListener('pagehide', onVisibility);
    return () => {
      document.removeEventListener('visibilitychange', onVisibility);
      window.removeEventListener('pagehide', onVisibility);
    };
  }, [syncProgress]);

  async function handleStartGame(size: GridSize, diff: Difficulty) {
    const s = await api.startGame(size, diff);
    hydrateSession(s);
  }

  function applyNumber(num: number) {
    if (!session || session.status !== 'in_progress' || paused || selectedIdx === null) return;
    if (session.initial_grid[selectedIdx] !== 0) return;

    if (notesMode && num !== 0) {
      const key = String(selectedIdx);
      const existing = session.notes[key] ?? [];
      const nextNotes = existing.includes(num) ? existing.filter((n) => n !== num) : [...existing, num].sort();
      const updated: GameSession = {
        ...session,
        notes: { ...session.notes, [key]: nextNotes },
      };
      setSession(updated);
      return;
    }

    const prevGrid = [...session.current_grid];
    if (prevGrid[selectedIdx] === num) return;

    setHistory((h) => [...h.slice(-29), prevGrid]);
    const nextGrid = [...prevGrid];
    nextGrid[selectedIdx] = num;

    const isMistake = num !== 0 && num !== session.solution_grid[selectedIdx];
    const nextNotes = { ...session.notes };
    delete nextNotes[String(selectedIdx)];

    const updated: GameSession = {
      ...session,
      current_grid: nextGrid,
      notes: nextNotes,
      mistakes_count: session.mistakes_count + (isMistake ? 1 : 0),
    };
    setSession(updated);
    void syncProgress(updated);
  }

  function handleUndo() {
    if (!session || history.length === 0 || paused) return;
    const prev = history[history.length - 1];
    setHistory((h) => h.slice(0, -1));
    const updated = { ...session, current_grid: prev };
    setSession(updated);
    void syncProgress(updated);
  }

  async function handleHint() {
    if (!session || session.status !== 'in_progress' || paused || hintCooldown > 0) return;
    try {
      const res = await api.requestHint(session.id, session.current_grid);
      const nextGrid = [...session.current_grid];
      nextGrid[res.hint.index] = res.hint.value;

      const updated: GameSession = {
        ...session,
        current_grid: nextGrid,
        hints_used: session.hints_used + 1,
      };
      setSession(updated);
      setSelectedIdx(res.hint.index);
      setHintFlashIdx(res.hint.index);
      setHintMessage(res.hint.message);
      setHintCooldown(res.hint_cooldown_seconds);
      window.setTimeout(() => setHintFlashIdx(null), 2500);
      void syncProgress(updated);
    } catch {
      // Backend enforces cooldown if client is out of sync
    }
  }

  // Keyboard support for desktop play
  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      if (!session || paused || session.status !== 'in_progress') return;
      const n = Number(e.key);
      if (n >= 1 && n <= session.grid_size) applyNumber(n);
      else if (e.key === 'Backspace' || e.key === 'Delete') applyNumber(0);
      else if (e.key.toLowerCase() === 'n') setNotesMode((m) => !m);
      else if (e.key.toLowerCase() === 'p') setPaused((p) => !p);
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  });

  if (booting) {
    return <div className="min-h-dvh flex items-center justify-center text-slate-400">Loading...</div>;
  }

  if (!profile) {
    return (
      <ProfileGate
        onAuthenticated={async (p) => {
          setProfile(p);
          try {
            const active = await api.getActiveGame();
            hydrateSession(active);
          } catch {
            setShowNewGame(true);
          }
        }}
      />
    );
  }

  const hintProgressPct = hintCooldown > 0 ? ((30 - hintCooldown) / 30) * 100 : 100;

  return (
    <div className="min-h-dvh flex flex-col justify-between max-w-lg mx-auto px-4 safe-top safe-bottom gap-3">
      {/* Top Bar */}
      <header className="flex items-center justify-between pt-1">
        <div className="flex items-center gap-2.5">
          <div
            className="h-9 w-9 rounded-full flex items-center justify-center font-bold text-sm text-white"
            style={{ backgroundColor: profile.avatar_color }}
          >
            {profile.name[0]?.toUpperCase()}
          </div>
          <div>
            <p className="text-sm font-semibold leading-tight">{profile.name}</p>
            {session && (
              <p className="text-xs text-slate-400 capitalize">
                {session.grid_size}×{session.grid_size} · {session.difficulty}
              </p>
            )}
          </div>
        </div>

        <div className="flex items-center gap-1.5">
          <a
            href="/"
            className="p-2 rounded-xl bg-slate-900 border border-slate-800 text-slate-300 hover:text-white hover:bg-slate-800"
            title="Back to Portal"
            aria-label="Back to Portal"
          >
            <Home className="h-4 w-4" />
          </a>
          <button
            onClick={() => setShowRecords(true)}
            className="p-2 rounded-xl bg-slate-900 border border-slate-800 text-amber-400 hover:bg-slate-800"
            title="Leaderboard & Stats"
          >
            <Trophy className="h-4 w-4" />
          </button>
          <button
            onClick={() => setShowNewGame(true)}
            className="p-2 rounded-xl bg-slate-900 border border-slate-800 text-indigo-400 hover:bg-slate-800"
            title="New Game"
          >
            <PlusCircle className="h-4 w-4" />
          </button>
          <button
            onClick={async () => {
              await syncProgress();
              await api.logout();
              setProfile(null);
              setSession(null);
            }}
            className="p-2 rounded-xl bg-slate-900 border border-slate-800 text-slate-400 hover:text-white"
            title="Switch Profile"
          >
            <LogOut className="h-4 w-4" />
          </button>
        </div>
      </header>

      {/* Main Play Area */}
      {session && (
        <main className="flex-1 flex flex-col justify-center gap-3">
          {/* Status Strip: Timer, Mistakes, Pause */}
          <div className="flex items-center justify-between px-1">
            <div className="flex items-center gap-4 text-sm">
              <span className="font-mono text-lg font-bold text-slate-100">{formatTime(elapsed)}</span>
              <span className="text-xs text-slate-400">
                Mistakes: <strong className={session.mistakes_count > 0 ? 'text-rose-400' : 'text-slate-200'}>{session.mistakes_count}</strong>
              </span>
            </div>

            {session.status === 'in_progress' && (
              <button
                onClick={() => {
                  const next = !paused;
                  setPaused(next);
                  if (next) void syncProgress();
                }}
                className="inline-flex items-center gap-1.5 rounded-xl bg-slate-900 border border-slate-800 px-3 py-1.5 text-xs font-semibold hover:bg-slate-800"
              >
                {paused ? <Play className="h-3.5 w-3.5" /> : <Pause className="h-3.5 w-3.5" />}
                {paused ? 'Resume' : 'Pause'}
              </button>
            )}
          </div>

          {/* Board */}
          <SudokuBoard
            size={session.grid_size}
            initialGrid={session.initial_grid}
            currentGrid={session.current_grid}
            solutionGrid={session.solution_grid}
            notes={session.notes}
            selectedIndex={selectedIdx}
            hintIndex={hintFlashIdx}
            paused={paused}
            onSelectCell={setSelectedIdx}
            onResume={() => setPaused(false)}
          />

          {/* Hint Feedback Banner */}
          {hintMessage && (
            <p className="text-center text-xs text-emerald-400 font-medium">{hintMessage}</p>
          )}

          {/* Completed Banner */}
          {session.status === 'completed' ? (
            <div className="rounded-2xl bg-emerald-500/15 border border-emerald-500/30 p-5 text-center space-y-3">
              <h2 className="text-xl font-bold text-emerald-300">Puzzle Solved!</h2>
              <p className="text-sm text-slate-300">
                Time: <strong className="font-mono text-white">{formatTime(elapsed)}</strong> · Hints: {session.hints_used} · Mistakes:{' '}
                {session.mistakes_count}
              </p>
              <button
                onClick={() => setShowNewGame(true)}
                className="rounded-xl bg-indigo-600 hover:bg-indigo-500 px-5 py-2.5 text-sm font-semibold"
              >
                Play Another
              </button>
            </div>
          ) : (
            <>
              {/* Action Controls + 30s Hint Cooldown Progress Bar */}
              <div className="grid grid-cols-4 gap-2">
                <button
                  onClick={handleUndo}
                  disabled={history.length === 0 || paused}
                  className="flex flex-col items-center justify-center gap-1 rounded-xl bg-slate-900 border border-slate-800 py-2.5 text-xs font-medium disabled:opacity-40 active:scale-95 transition"
                >
                  <Undo2 className="h-4 w-4" /> Undo
                </button>
                <button
                  onClick={() => applyNumber(0)}
                  disabled={paused}
                  className="flex flex-col items-center justify-center gap-1 rounded-xl bg-slate-900 border border-slate-800 py-2.5 text-xs font-medium disabled:opacity-40 active:scale-95 transition"
                >
                  <Eraser className="h-4 w-4" /> Erase
                </button>
                <button
                  onClick={() => setNotesMode((m) => !m)}
                  disabled={paused}
                  className={`flex flex-col items-center justify-center gap-1 rounded-xl border py-2.5 text-xs font-medium active:scale-95 transition ${
                    notesMode
                      ? 'bg-indigo-600 border-indigo-500 text-white'
                      : 'bg-slate-900 border-slate-800 text-slate-200'
                  }`}
                >
                  <Pencil className="h-4 w-4" /> Notes
                </button>
                <button
                  onClick={handleHint}
                  disabled={paused || hintCooldown > 0}
                  className="relative overflow-hidden flex flex-col items-center justify-center gap-1 rounded-xl bg-slate-900 border border-slate-800 py-2.5 text-xs font-medium disabled:cursor-not-allowed active:scale-95 transition"
                >
                  {hintCooldown > 0 && (
                    <div
                      className="absolute inset-y-0 left-0 bg-indigo-500/25 transition-all duration-1000 ease-linear"
                      style={{ width: `${hintProgressPct}%` }}
                    />
                  )}
                  <Lightbulb className={`relative z-10 h-4 w-4 ${hintCooldown > 0 ? 'text-slate-400' : 'text-amber-400'}`} />
                  <span className="relative z-10">{hintCooldown > 0 ? `${hintCooldown}s` : 'Hint'}</span>
                </button>
              </div>

              {/* Number Pad */}
              <div
                className="grid gap-1.5"
                style={{ gridTemplateColumns: `repeat(${session.grid_size}, minmax(0, 1fr))` }}
              >
                {Array.from({ length: session.grid_size }, (_, i) => i + 1).map((num) => {
                  const placed = session.current_grid.filter((v, idx) => v === num && v === session.solution_grid[idx]).length;
                  const remaining = session.grid_size - placed;
                  return (
                    <button
                      key={num}
                      disabled={paused || remaining <= 0}
                      onClick={() => applyNumber(num)}
                      className="flex flex-col items-center justify-center rounded-xl bg-slate-900 hover:bg-slate-800 border border-slate-800 py-2.5 active:scale-95 transition disabled:opacity-25"
                    >
                      <span className="text-xl font-bold leading-none">{num}</span>
                      <span className="text-[10px] text-slate-500 mt-1">{remaining}</span>
                    </button>
                  );
                })}
              </div>
            </>
          )}
        </main>
      )}

      {/* New Game Modal */}
      {showNewGame && (
        <div className="fixed inset-0 z-40 bg-slate-950/80 backdrop-blur-sm flex items-end sm:items-center justify-center p-4">
          <div className="w-full max-w-sm rounded-2xl bg-slate-900 border border-slate-800 p-6 space-y-5">
            <h2 className="text-xl font-bold text-center">New Sudoku</h2>

            <div className="space-y-2">
              <p className="text-xs font-medium text-slate-400">Grid Size</p>
              <div className="grid grid-cols-3 gap-2">
                {([4, 6, 9] as GridSize[]).map((s) => (
                  <button
                    key={s}
                    onClick={() => {
                      setPickSize(s);
                      if (!DIFFICULTIES_BY_SIZE[s].includes(pickDiff)) {
                        setPickDiff(DIFFICULTIES_BY_SIZE[s][0]);
                      }
                    }}
                    className={`py-2.5 rounded-xl font-semibold border transition ${
                      pickSize === s
                        ? 'bg-indigo-600 border-indigo-500 text-white'
                        : 'bg-slate-950 border-slate-800 text-slate-300'
                    }`}
                  >
                    {s}×{s}
                  </button>
                ))}
              </div>
            </div>

            <div className="space-y-2">
              <p className="text-xs font-medium text-slate-400">Difficulty</p>
              <div className="grid grid-cols-2 gap-2">
                {DIFFICULTIES_BY_SIZE[pickSize].map((d) => (
                  <button
                    key={d}
                    onClick={() => setPickDiff(d)}
                    className={`py-2.5 rounded-xl capitalize font-semibold border transition ${
                      pickDiff === d
                        ? 'bg-indigo-600 border-indigo-500 text-white'
                        : 'bg-slate-950 border-slate-800 text-slate-300'
                    }`}
                  >
                    {d}
                  </button>
                ))}
              </div>
            </div>

            <div className="flex gap-2 pt-1">
              {session && (
                <button
                  onClick={() => setShowNewGame(false)}
                  className="flex-1 py-3 rounded-xl bg-slate-800 font-semibold text-sm"
                >
                  Cancel
                </button>
              )}
              <button
                onClick={() => handleStartGame(pickSize, pickDiff)}
                className="flex-1 py-3 rounded-xl bg-indigo-600 hover:bg-indigo-500 font-semibold text-sm"
              >
                Start Game
              </button>
            </div>
          </div>
        </div>
      )}

      {showRecords && (
        <LeaderboardModal
          initialSize={session?.grid_size ?? 9}
          initialDifficulty={session?.difficulty ?? 'medium'}
          onClose={() => setShowRecords(false)}
        />
      )}
    </div>
  );
}
