import { EyeOff, Play } from 'lucide-react';
import type { GridSize } from '../types';

interface Props {
  size: GridSize;
  initialGrid: number[];
  currentGrid: number[];
  solutionGrid: number[];
  notes: Record<string, number[]>;
  selectedIndex: number | null;
  hintIndex: number | null;
  paused: boolean;
  onSelectCell: (idx: number) => void;
  onResume: () => void;
}

export function SudokuBoard({
  size,
  initialGrid,
  currentGrid,
  solutionGrid,
  notes,
  selectedIndex,
  hintIndex,
  paused,
  onSelectCell,
  onResume,
}: Props) {
  const boxRows = size === 9 ? 3 : 2;
  const boxCols = size === 4 ? 2 : 3;

  const selRow = selectedIndex !== null ? Math.floor(selectedIndex / size) : -1;
  const selCol = selectedIndex !== null ? selectedIndex % size : -1;
  const selBox =
    selectedIndex !== null ? Math.floor(selRow / boxRows) * (size / boxCols) + Math.floor(selCol / boxCols) : -1;
  const selVal = selectedIndex !== null ? currentGrid[selectedIndex] : 0;

  return (
    <div className="relative w-full max-w-[min(92vw,460px)] aspect-square mx-auto select-none">
      {/* Anti-cheat pause veil: completely hides grid numbers */}
      {paused && (
        <div className="absolute inset-0 z-20 rounded-2xl bg-slate-900/95 backdrop-blur-xl border border-slate-700 flex flex-col items-center justify-center gap-4 p-6 text-center">
          <div className="h-14 w-14 rounded-2xl bg-indigo-500/20 text-indigo-400 flex items-center justify-center">
            <EyeOff className="h-7 w-7" />
          </div>
          <div>
            <h3 className="text-xl font-bold">Game Paused</h3>
            <p className="text-sm text-slate-400 mt-1">Board hidden while the clock is stopped</p>
          </div>
          <button
            onClick={onResume}
            className="mt-2 inline-flex items-center gap-2 rounded-xl bg-indigo-600 hover:bg-indigo-500 active:scale-95 px-6 py-3 font-semibold transition"
          >
            <Play className="h-5 w-5 fill-current" /> Resume Game
          </button>
        </div>
      )}

      <div
        className={`grid h-full w-full rounded-2xl overflow-hidden border-2 border-slate-500 bg-slate-900 shadow-2xl ${
          paused ? 'invisible' : 'visible'
        }`}
        style={{ gridTemplateColumns: `repeat(${size}, minmax(0, 1fr))` }}
      >
        {currentGrid.map((val, idx) => {
          const r = Math.floor(idx / size);
          const c = idx % size;
          const b = Math.floor(r / boxRows) * (size / boxCols) + Math.floor(c / boxCols);

          const isGiven = initialGrid[idx] !== 0;
          const isSelected = idx === selectedIndex;
          const isPeer = selectedIndex !== null && (r === selRow || c === selCol || b === selBox);
          const isSameNum = selVal !== 0 && val === selVal;
          const isMistake = val !== 0 && val !== solutionGrid[idx];
          const isHint = idx === hintIndex;

          const borderRight = (c + 1) % boxCols === 0 && c !== size - 1 ? 'border-r-2 border-r-slate-500' : 'border-r border-r-slate-800';
          const borderBottom = (r + 1) % boxRows === 0 && r !== size - 1 ? 'border-b-2 border-b-slate-500' : 'border-b border-b-slate-800';

          let bg = 'bg-slate-900';
          if (isMistake) bg = 'bg-rose-500/25';
          else if (isSelected) bg = 'bg-indigo-500/35';
          else if (isHint) bg = 'bg-emerald-500/25';
          else if (isSameNum) bg = 'bg-indigo-500/20';
          else if (isPeer) bg = 'bg-slate-800/75';

          let textColor = isGiven ? 'text-slate-100 font-bold' : 'text-indigo-300 font-semibold';
          if (isMistake) textColor = 'text-rose-400 font-bold';
          else if (isHint) textColor = 'text-emerald-300 font-bold';

          const cellNotes = notes[String(idx)] ?? [];
          const textSize = size === 4 ? 'text-3xl' : size === 6 ? 'text-2xl' : 'text-xl sm:text-2xl';

          return (
            <button
              key={idx}
              type="button"
              onClick={() => onSelectCell(idx)}
              className={`relative flex items-center justify-center transition-colors ${borderRight} ${borderBottom} ${bg} ${
                isSelected ? 'ring-2 ring-inset ring-indigo-400' : ''
              }`}
            >
              {val !== 0 ? (
                <span className={`${textSize} ${textColor} leading-none`}>{val}</span>
              ) : cellNotes.length > 0 ? (
                <div
                  className="grid w-full h-full p-0.5 place-items-center text-[9px] sm:text-[10px] leading-none text-slate-400"
                  style={{ gridTemplateColumns: `repeat(${boxCols}, minmax(0, 1fr))` }}
                >
                  {Array.from({ length: size }, (_, n) => n + 1).map((n) => (
                    <span key={n} className={cellNotes.includes(n) ? 'opacity-100' : 'opacity-0'}>
                      {n}
                    </span>
                  ))}
                </div>
              ) : null}
            </button>
          );
        })}
      </div>
    </div>
  );
}
