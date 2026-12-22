import { useEffect, useMemo, useRef, useState } from "react";
import { api } from "../api";
import { sfx } from "../sound";
import type { Block, Level, Point } from "../types";

interface Props {
  level: Level;
  isDaily: boolean;
  playerId: string;
  onExit: (refreshStats: boolean) => void;
  onNextLevel?: () => void;
}

function gcd(a: number, b: number): number {
  a = Math.abs(a);
  b = Math.abs(b);
  while (b !== 0) {
    const t = b;
    b = a % b;
    a = t;
  }
  return a || 1;
}

function sumBlocks(blocks: Block[]) {
  let num = 0;
  let den = 1;
  const terms: string[] = [];
  for (const b of blocks) {
    const nextNum = num * b.den + b.num * den;
    const nextDen = den * b.den;
    const g = gcd(nextNum, nextDen);
    num = nextNum / g;
    den = nextDen / g;
    if (terms.length === 0) terms.push(b.label);
    else if (b.num < 0) terms.push(`- ${b.label.replace("-", "")}`);
    else terms.push(`+ ${b.label}`);
  }
  const label = den === 1 || num === 0 ? `${num}` : `${num}/${den}`;
  return { num, den, label, equation: terms.length ? `${terms.join(" ")} = ${label}` : "" };
}

function blockWidthPx(b: Block) {
  return Math.max(58, Math.min(132, Math.round(b.widthUnits * 22 + 34)));
}

const BLOCK_H = 44;
const MONSTER_R = 34;

export function Stage({ level, isDaily, playerId, onExit, onNextLevel }: Props) {
  const svgRef = useRef<SVGSVGElement | null>(null);
  const startRef = useRef(Date.now());
  const prevOpenRef = useRef(false);

  const [trayIds, setTrayIds] = useState<string[]>([]);
  const [blockPos, setBlockPos] = useState<Record<string, Point>>(() =>
    Object.fromEntries(level.blocks.map((b) => [b.id, b.spawn]))
  );
  const [monsterPos, setMonsterPos] = useState<Point>(level.monsterSpawn);
  const [dragging, setDragging] = useState<null | { kind: "block"; id: string } | { kind: "monster" }>(null);
  const [moves, setMoves] = useState(0);
  const [soundOn, setSoundOn] = useState(sfx.enabled);
  const [cleared, setCleared] = useState<null | { stars: number; xpEarned: number }>(null);

  // Reset stage whenever level changes
  useEffect(() => {
    startRef.current = Date.now();
    prevOpenRef.current = false;
    setTrayIds([]);
    setBlockPos(Object.fromEntries(level.blocks.map((b) => [b.id, b.spawn])));
    setMonsterPos(level.monsterSpawn);
    setDragging(null);
    setMoves(0);
    setCleared(null);
  }, [level]);

  const placedBlocks = useMemo(
    () => trayIds.map((id) => level.blocks.find((b) => b.id === id)!).filter(Boolean),
    [trayIds, level.blocks]
  );

  const evalState = useMemo(() => {
    const s = sumBlocks(placedBlocks);
    const open = placedBlocks.length > 0 && s.num * level.tray.targetDen === level.tray.targetNum * s.den;
    return { ...s, open };
  }, [placedBlocks, level.tray.targetNum, level.tray.targetDen]);

  useEffect(() => {
    if (evalState.open && !prevOpenRef.current) {
      sfx.gateOpen();
    }
    prevOpenRef.current = evalState.open;
  }, [evalState.open]);

  function clientToSvg(clientX: number, clientY: number): Point {
    const svg = svgRef.current;
    if (!svg) return { x: 0, y: 0 };
    const rect = svg.getBoundingClientRect();
    return {
      x: ((clientX - rect.left) / rect.width) * level.stageWidth,
      y: ((clientY - rect.top) / rect.height) * level.stageHeight,
    };
  }

  // Layout snapped blocks neatly inside the tray
  function trayPositions(ids: string[]): Record<string, Point> {
    const out: Record<string, Point> = {};
    let curX = level.tray.rect.x + 10;
    const y = level.tray.rect.y + 4;
    for (const id of ids) {
      const b = level.blocks.find((blk) => blk.id === id);
      if (!b) continue;
      const w = blockWidthPx(b);
      out[id] = { x: curX + w / 2, y: y + BLOCK_H / 2 };
      curX += w + 6;
    }
    return out;
  }

  function handlePointerMove(e: React.PointerEvent<SVGSVGElement>) {
    if (!dragging || cleared) return;
    const pt = clientToSvg(e.clientX, e.clientY);

    if (dragging.kind === "block") {
      setBlockPos((prev) => ({
        ...prev,
        [dragging.id]: {
          x: Math.max(40, Math.min(level.stageWidth - 40, pt.x)),
          y: Math.max(40, Math.min(level.stageHeight - 40, pt.y)),
        },
      }));
    } else {
      // Monster movement with closed-gate collision barrier
      const maxX = evalState.open ? level.stageWidth - MONSTER_R : level.gate.rect.x - MONSTER_R - 4;
      const clampedX = Math.max(MONSTER_R, Math.min(maxX, pt.x));
      const clampedY = Math.max(80, Math.min(level.monsterSpawn.y, pt.y));

      if (!evalState.open && pt.x > maxX + 12) {
        sfx.bonk();
      }
      setMonsterPos({ x: clampedX, y: clampedY });

      // Check portal entry
      if (evalState.open) {
        const dx = clampedX - level.portal.center.x;
        const dy = clampedY - level.portal.center.y;
        if (Math.hypot(dx, dy) < level.portal.radius + 14) {
          setDragging(null);
          triggerWin();
        }
      }
    }
  }

  function handlePointerUp() {
    if (!dragging || cleared) return;
    if (dragging.kind === "block") {
      const id = dragging.id;
      const pos = blockPos[id];
      const tr = level.tray.rect;
      const inTray =
        pos.x >= tr.x - 30 &&
        pos.x <= tr.x + tr.w + 30 &&
        pos.y >= tr.y - 50 &&
        pos.y <= tr.y + tr.h + 40;

      setMoves((m) => m + 1);
      setTrayIds((prev) => {
        let next = prev.filter((x) => x !== id);
        if (inTray && next.length < level.tray.maxSlots) {
          next = [...next, id];
          sfx.snap();
        }
        const snapped = trayPositions(next);
        setBlockPos((curr) => {
          const updated = { ...curr };
          for (const b of level.blocks) {
            if (snapped[b.id]) updated[b.id] = snapped[b.id];
            else if (b.id === id && !inTray) updated[b.id] = b.spawn;
          }
          return updated;
        });
        return next;
      });
    } else {
      // Gently settle monster back to floor height
      setMonsterPos((p) => ({ x: p.x, y: level.monsterSpawn.y }));
    }
    setDragging(null);
  }

  async function triggerWin() {
    sfx.win();
    const durationMs = Date.now() - startRef.current;
    let stars = 3;
    let xpEarned = level.xpReward;
    try {
      const res = await api.completeLevel({
        playerId,
        worldId: level.worldId,
        levelNum: level.levelNum,
        seed: level.seed,
        isDaily,
        moves: Math.max(1, moves),
        durationMs,
      });
      stars = res.stars;
      xpEarned = res.xpEarned;
    } catch {
      // Keep playable offline
    }
    setCleared({ stars, xpEarned });
  }

  function resetLevel() {
    setTrayIds([]);
    setBlockPos(Object.fromEntries(level.blocks.map((b) => [b.id, b.spawn])));
    setMonsterPos(level.monsterSpawn);
    setMoves(0);
  }

  const toggleSound = () => {
    sfx.enabled = !sfx.enabled;
    setSoundOn(sfx.enabled);
  };

  return (
    <div className="min-h-dvh flex flex-col justify-between p-3 sm:p-5 max-w-4xl mx-auto safe-top safe-bottom">
      {/* Top HUD */}
      <div className="flex items-center justify-between gap-2 mb-2">
        <button
          onClick={() => onExit(false)}
          className="px-3 py-1.5 rounded-xl bg-slate-800 border border-slate-700 text-sm font-bold text-slate-200"
        >
          ← Worlds
        </button>

        <div className="text-center">
          <div className="text-sm font-extrabold text-white">
            {isDaily ? "Daily Puzzle" : `Level ${level.levelNum}`} · Target{" "}
            <span className="text-amber-300">{level.tray.targetLabel}</span>
          </div>
          <div className="text-[11px] text-slate-400">{level.hint}</div>
        </div>

        <div className="flex gap-1.5">
          <button
            onClick={resetLevel}
            className="px-3 py-1.5 rounded-xl bg-slate-800 border border-slate-700 text-sm font-bold text-slate-200"
          >
            ↺
          </button>
          <button
            onClick={toggleSound}
            className="px-3 py-1.5 rounded-xl bg-slate-800 border border-slate-700 text-sm font-bold text-slate-200"
          >
            {soundOn ? "🔊" : "🔇"}
          </button>
        </div>
      </div>

      {/* 2D Interactive SVG Stage */}
      <div className="relative flex-1 flex items-center justify-center">
        <svg
          ref={svgRef}
          viewBox={`0 0 ${level.stageWidth} ${level.stageHeight}`}
          onPointerMove={handlePointerMove}
          onPointerUp={handlePointerUp}
          onPointerCancel={handlePointerUp}
          className="w-full max-h-[74dvh] rounded-3xl bg-slate-900 border-2 border-slate-800 shadow-2xl select-none touch-none"
        >
          {/* Background subtle grid */}
          <defs>
            <pattern id="mm-grid" width="40" height="40" patternUnits="userSpaceOnUse">
              <path d="M 40 0 L 0 0 0 40" fill="none" stroke="#1e293b" strokeWidth="1" />
            </pattern>
          </defs>
          <rect width={level.stageWidth} height={level.stageHeight} fill="url(#mm-grid)" />

          {/* Live Equation Banner */}
          {evalState.equation && (
            <g>
              <rect
                x="320"
                y="24"
                width="360"
                height="48"
                rx="14"
                fill={evalState.open ? "#065f46" : "#1e293b"}
                stroke={evalState.open ? "#34d399" : "#475569"}
                strokeWidth="2.5"
              />
              <text x="500" y="56" textAnchor="middle" fill="#ffffff" fontSize="24" fontWeight="800">
                {evalState.equation} {evalState.open ? "✓" : ""}
              </text>
            </g>
          )}

          {/* Platforms & Floor */}
          {level.platforms.map((p, i) => (
            <rect
              key={i}
              x={p.x}
              y={p.y}
              width={p.w}
              height={p.h}
              rx={i === level.platforms.length - 1 ? 0 : 9}
              fill={i === level.platforms.length - 1 ? "#1e293b" : "#334155"}
              stroke="#475569"
              strokeWidth="2"
            />
          ))}

          {/* Wire from Tray to Mechanical Gate */}
          <path
            d={`M ${level.gate.wireTo.x} ${level.gate.wireTo.y} L ${level.gate.rect.x + 12} ${level.gate.wireTo.y} L ${level.gate.rect.x + 12} ${level.gate.rect.y + level.gate.rect.h}`}
            fill="none"
            stroke={evalState.open ? "#34d399" : "#475569"}
            strokeWidth="5"
            strokeDasharray={evalState.open ? "none" : "10 8"}
          />

          {/* Recessed Target Pressure Tray */}
          <g>
            <rect
              x={level.tray.rect.x}
              y={level.tray.rect.y}
              width={level.tray.rect.w}
              height={level.tray.rect.h}
              rx="12"
              fill={evalState.open ? "#064e3b" : "#0f172a"}
              stroke={evalState.open ? "#34d399" : "#f59e0b"}
              strokeWidth="3.5"
            />
            <text
              x={level.tray.rect.x + level.tray.rect.w / 2}
              y={level.tray.rect.y + level.tray.rect.h + 26}
              textAnchor="middle"
              fill={evalState.open ? "#34d399" : "#fbbf24"}
              fontSize="20"
              fontWeight="800"
            >
              Target: {level.tray.targetLabel} (Now: {evalState.label})
            </text>
          </g>

          {/* Swinging Mechanical Gate */}
          <g
            style={{
              transformOrigin: `${level.gate.hinge.x}px ${level.gate.hinge.y}px`,
              transform: evalState.open ? "rotate(-86deg)" : "rotate(0deg)",
              transition: "transform 0.45s cubic-bezier(0.34, 1.56, 0.64, 1)",
            }}
          >
            <rect
              x={level.gate.rect.x}
              y={level.gate.rect.y}
              width={level.gate.rect.w}
              height={level.gate.rect.h}
              rx="8"
              fill={evalState.open ? "#10b981" : "#ef4444"}
              stroke="#0f172a"
              strokeWidth="3"
            />
            <circle cx={level.gate.hinge.x} cy={level.gate.hinge.y + 8} r="7" fill="#e2e8f0" />
          </g>

          {/* Exit Portal */}
          <g>
            <circle
              cx={level.portal.center.x}
              cy={level.portal.center.y}
              r={level.portal.radius}
              fill={evalState.open ? "#0ea5e9" : "#1e293b"}
              opacity={evalState.open ? 0.35 : 0.4}
            />
            <circle
              cx={level.portal.center.x}
              cy={level.portal.center.y}
              r={level.portal.radius - 10}
              fill="none"
              stroke={evalState.open ? "#38bdf8" : "#64748b"}
              strokeWidth="6"
              strokeDasharray="16 10"
              className={evalState.open ? "portal-spin" : ""}
            />
            <text
              x={level.portal.center.x}
              y={level.portal.center.y + 6}
              textAnchor="middle"
              fill={evalState.open ? "#e0f2fe" : "#94a3b8"}
              fontSize="14"
              fontWeight="800"
            >
              {evalState.open ? "EXIT" : "LOCKED"}
            </text>
          </g>

          {/* Draggable Proportional Number Blocks */}
          {level.blocks.map((b) => {
            const pos = blockPos[b.id] ?? b.spawn;
            const w = blockWidthPx(b);
            const isActive = dragging?.kind === "block" && dragging.id === b.id;

            return (
              <g
                key={b.id}
                transform={`translate(${pos.x - w / 2}, ${pos.y - BLOCK_H / 2})`}
                onPointerDown={(e) => {
                  e.currentTarget.setPointerCapture(e.pointerId);
                  setDragging({ kind: "block", id: b.id });
                }}
                style={{ cursor: "grab" }}
              >
                <rect
                  width={w}
                  height={BLOCK_H}
                  rx="12"
                  fill={b.color}
                  stroke={isActive ? "#ffffff" : "#0f172a"}
                  strokeWidth={isActive ? 4 : 2.5}
                />
                <text
                  x={w / 2}
                  y={BLOCK_H / 2 + 8}
                  textAnchor="middle"
                  fill="#ffffff"
                  fontSize="22"
                  fontWeight="900"
                  style={{ pointerEvents: "none" }}
                >
                  {b.label}
                </text>
              </g>
            );
          })}

          {/* Draggable Bouncy Monster */}
          <g
            transform={`translate(${monsterPos.x}, ${monsterPos.y})`}
            onPointerDown={(e) => {
              e.currentTarget.setPointerCapture(e.pointerId);
              setDragging({ kind: "monster" });
            }}
            style={{ cursor: "grab" }}
          >
            {/* Horns */}
            <polygon points="-22,-22 -30,-42 -10,-30" fill="#f59e0b" />
            <polygon points="22,-22 30,-42 10,-30" fill="#f59e0b" />
            {/* Body */}
            <circle r={MONSTER_R} fill="#6366f1" stroke="#c7d2fe" strokeWidth="3.5" />
            {/* Eyes */}
            <circle cx="-11" cy="-6" r="8" fill="#ffffff" />
            <circle cx="11" cy="-6" r="8" fill="#ffffff" />
            <circle cx="-9" cy="-6" r="4" fill="#0f172a" />
            <circle cx="13" cy="-6" r="4" fill="#0f172a" />
            {/* Smile */}
            <path d="M -12 12 Q 0 22 12 12" fill="none" stroke="#ffffff" strokeWidth="3.5" strokeLinecap="round" />
          </g>
        </svg>

        {/* Level Cleared Overlay */}
        {cleared && (
          <div className="absolute inset-0 flex items-center justify-center bg-slate-950/75 backdrop-blur-sm rounded-3xl p-4">
            <div className="w-full max-w-xs rounded-3xl bg-slate-900 border border-slate-700 p-6 text-center space-y-4 shadow-2xl">
              <div className="text-4xl">{"⭐".repeat(cleared.stars)}</div>
              <div>
                <h2 className="text-2xl font-black text-emerald-400">Level Clear!</h2>
                <p className="text-sm text-indigo-300 font-bold mt-1">+{cleared.xpEarned} XP</p>
              </div>
              <div className="flex gap-2">
                <button
                  onClick={() => onExit(true)}
                  className="flex-1 py-3 rounded-2xl bg-slate-800 border border-slate-700 font-bold text-white"
                >
                  Worlds
                </button>
                {onNextLevel && (
                  <button
                    onClick={onNextLevel}
                    className="flex-1 py-3 rounded-2xl bg-indigo-500 hover:bg-indigo-400 font-extrabold text-white"
                  >
                    Next →
                  </button>
                )}
              </div>
            </div>
          </div>
        )}
      </div>

      {/* Bottom Status Hint */}
      <div className="text-center text-xs text-slate-400 mt-2">
        {evalState.open
          ? "Gate unlocked! Drag the monster into the blue EXIT portal."
          : "Drag number blocks onto the yellow tray to unlock the red gate."}
      </div>
    </div>
  );
}
