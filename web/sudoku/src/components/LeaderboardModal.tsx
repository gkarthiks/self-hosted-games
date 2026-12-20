import { useEffect, useState } from 'react';
import { Trophy, X } from 'lucide-react';
import { api } from '../api';
import { DIFFICULTIES_BY_SIZE, formatTime, type Difficulty, type GridSize, type LeaderboardEntry, type StatRow } from '../types';

interface Props {
  initialSize: GridSize;
  initialDifficulty: Difficulty;
  onClose: () => void;
}

export function LeaderboardModal({ initialSize, initialDifficulty, onClose }: Props) {
  const [tab, setTab] = useState<'leaderboard' | 'stats'>('leaderboard');
  const [size, setSize] = useState<GridSize>(initialSize);
  const [diff, setDiff] = useState<Difficulty>(initialDifficulty);
  const [entries, setEntries] = useState<LeaderboardEntry[]>([]);
  const [stats, setStats] = useState<StatRow[]>([]);

  useEffect(() => {
    if (!DIFFICULTIES_BY_SIZE[size].includes(diff)) {
      setDiff(DIFFICULTIES_BY_SIZE[size][0]);
    }
  }, [size, diff]);

  useEffect(() => {
    if (tab === 'leaderboard') {
      api.getLeaderboard(size, diff).then(setEntries).catch(() => setEntries([]));
    } else {
      api.getStats().then(setStats).catch(() => setStats([]));
    }
  }, [tab, size, diff]);

  return (
    <div className="fixed inset-0 z-40 bg-slate-950/80 backdrop-blur-sm flex items-end sm:items-center justify-center p-4">
      <div className="w-full max-w-md rounded-2xl bg-slate-900 border border-slate-800 p-5 space-y-4 max-h-[85dvh] flex flex-col">
        <div className="flex items-center justify-between">
          <div className="flex items-center gap-2 font-bold text-lg">
            <Trophy className="h-5 w-5 text-amber-400" />
            <span>Records</span>
          </div>
          <button onClick={onClose} className="p-1.5 text-slate-400 hover:text-white">
            <X className="h-5 w-5" />
          </button>
        </div>

        <div className="grid grid-cols-2 rounded-xl bg-slate-950 p-1 text-sm font-medium">
          <button
            onClick={() => setTab('leaderboard')}
            className={`py-2 rounded-lg transition ${tab === 'leaderboard' ? 'bg-indigo-600 text-white' : 'text-slate-400'}`}
          >
            Fastest Times
          </button>
          <button
            onClick={() => setTab('stats')}
            className={`py-2 rounded-lg transition ${tab === 'stats' ? 'bg-indigo-600 text-white' : 'text-slate-400'}`}
          >
            My Stats
          </button>
        </div>

        {tab === 'leaderboard' ? (
          <>
            <div className="flex gap-2">
              {([4, 6, 9] as GridSize[]).map((s) => (
                <button
                  key={s}
                  onClick={() => setSize(s)}
                  className={`flex-1 py-1.5 rounded-lg text-xs font-semibold border ${
                    size === s ? 'bg-indigo-500/20 border-indigo-400 text-indigo-300' : 'border-slate-800 text-slate-400'
                  }`}
                >
                  {s}×{s}
                </button>
              ))}
            </div>
            <div className="flex gap-1.5">
              {DIFFICULTIES_BY_SIZE[size].map((d) => (
                <button
                  key={d}
                  onClick={() => setDiff(d)}
                  className={`flex-1 py-1.5 rounded-lg text-xs capitalize font-medium ${
                    diff === d ? 'bg-slate-800 text-white' : 'text-slate-400 hover:text-slate-200'
                  }`}
                >
                  {d}
                </button>
              ))}
            </div>

            <div className="overflow-y-auto space-y-2 pr-1">
              {entries.length === 0 ? (
                <p className="text-center text-sm text-slate-500 py-8">No completed games for this tier yet.</p>
              ) : (
                entries.map((e, i) => (
                  <div
                    key={`${e.profile_id}-${e.completed_at}`}
                    className="flex items-center justify-between rounded-xl bg-slate-950/70 border border-slate-800/80 px-3.5 py-2.5"
                  >
                    <div className="flex items-center gap-3">
                      <span className="w-5 text-xs font-bold text-slate-500">#{i + 1}</span>
                      <div
                        className="h-8 w-8 rounded-full flex items-center justify-center text-xs font-bold text-white"
                        style={{ backgroundColor: e.avatar_color }}
                      >
                        {e.profile_name[0]?.toUpperCase()}
                      </div>
                      <div>
                        <p className="text-sm font-semibold">{e.profile_name}</p>
                        <p className="text-[11px] text-slate-400">
                          {e.hints_used} hints · {e.mistakes_count} mistakes
                        </p>
                      </div>
                    </div>
                    <span className="font-mono font-bold text-indigo-300">{formatTime(e.elapsed_seconds)}</span>
                  </div>
                ))
              )}
            </div>
          </>
        ) : (
          <div className="overflow-y-auto space-y-2 pr-1">
            {stats.length === 0 ? (
              <p className="text-center text-sm text-slate-500 py-8">Complete your first puzzle to track stats.</p>
            ) : (
              stats.map((s) => (
                <div
                  key={`${s.grid_size}-${s.difficulty}`}
                  className="flex items-center justify-between rounded-xl bg-slate-950/70 border border-slate-800/80 px-4 py-3"
                >
                  <div>
                    <p className="font-semibold text-sm capitalize">
                      {s.grid_size}×{s.grid_size} · {s.difficulty}
                    </p>
                    <p className="text-xs text-slate-400">{s.completed_count} solved</p>
                  </div>
                  <div className="text-right font-mono text-xs">
                    <p className="text-emerald-400 font-bold">Best {formatTime(s.best_seconds)}</p>
                    <p className="text-slate-400">Avg {formatTime(s.avg_seconds)}</p>
                  </div>
                </div>
              ))
            )}
          </div>
        )}
      </div>
    </div>
  );
}
