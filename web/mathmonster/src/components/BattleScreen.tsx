import { useEffect, useRef, useState } from "react";
import { api } from "../api";
import { sfx } from "../sound";
import type { Battle, DuelEntry } from "../types";
import { MonsterSprite } from "./MonsterSprite";

interface Props {
  battle: Battle;
  playerName: string;
  onExit: (refreshStats: boolean) => void;
}

function streakMultiplier(streak: number) {
  if (streak >= 10) return 5;
  if (streak >= 6) return 3;
  if (streak >= 3) return 2;
  return 1;
}

export function BattleScreen({ battle, playerName, onExit }: Props) {
  const bossMaxHp = battle.boss?.maxHp ?? battle.questions.length * 20;
  const bossAttack = battle.boss?.attackDamage ?? 20;

  const [qIdx, setQIdx] = useState(0);
  const [bossHp, setBossHp] = useState(bossMaxHp);
  const [playerHp, setPlayerHp] = useState(battle.playerMaxHp);
  const [streak, setStreak] = useState(0);
  const [maxStreak, setMaxStreak] = useState(0);
  const [score, setScore] = useState(0);
  const [correctCount, setCorrectCount] = useState(0);

  const [timeLeftMs, setTimeLeftMs] = useState(battle.timeLimitSec * 1000);
  const [spriteState, setSpriteState] = useState<"idle" | "hit" | "attack" | "defeat">("idle");
  const [popup, setPopup] = useState<{ id: number; text: string; color: string } | null>(null);
  const [locked, setLocked] = useState(false);
  const [selectedChoice, setSelectedChoice] = useState<string | null>(null);
  const [soundOn, setSoundOn] = useState(sfx.enabled);

  const [finished, setFinished] = useState<null | { won: boolean; xpEarned: number; durationMs: number }>(null);
  const [duelBoard, setDuelBoard] = useState<DuelEntry[]>([]);

  const battleStartRef = useRef(Date.now());
  const qStartRef = useRef(Date.now());

  const currentQ = battle.questions[qIdx];

  // Countdown timer per question
  useEffect(() => {
    if (finished || locked || !currentQ) return;
    qStartRef.current = Date.now();
    const limitMs = currentQ.timeLimitSec * 1000;
    setTimeLeftMs(limitMs);

    const iv = window.setInterval(() => {
      const remaining = Math.max(0, limitMs - (Date.now() - qStartRef.current));
      setTimeLeftMs(remaining);
      if (remaining === 0) {
        window.clearInterval(iv);
        handleAnswer(""); // timeout counts as miss
      }
    }, 50);

    return () => window.clearInterval(iv);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [qIdx, finished]);

  async function finishRun(won: boolean, finalScore: number, finalCorrect: number, finalMaxStreak: number) {
    const durationMs = Date.now() - battleStartRef.current;
    if (won) {
      setSpriteState("defeat");
      sfx.victory();
    } else {
      sfx.defeat();
    }

    let xpEarned = finalCorrect * 10;
    try {
      const saved = await api.completeBattle({
        mode: battle.mode,
        seed: battle.seed,
        bossId: battle.boss?.id,
        grade: battle.grade,
        topic: battle.topic,
        won,
        score: finalScore,
        maxStreak: finalMaxStreak,
        correctCount: finalCorrect,
        totalQuestions: battle.questions.length,
        durationMs,
      });
      xpEarned = saved.xpEarned;
      if (battle.mode === "duel") {
        const lb = await api.getDuelLeaderboard(battle.seed);
        setDuelBoard(lb.entries);
      }
    } catch {
      // Keep UI responsive even if offline save fails
    }

    setFinished({ won, xpEarned, durationMs });
  }

  function handleAnswer(choice: string) {
    if (locked || finished || !currentQ) return;
    setLocked(true);
    setSelectedChoice(choice);

    const elapsedMs = Date.now() - qStartRef.current;
    const isCorrect = choice === currentQ.answer;

    let nextBossHp = bossHp;
    let nextPlayerHp = playerHp;
    let nextStreak = streak;
    let nextMaxStreak = maxStreak;
    let nextScore = score;
    let nextCorrect = correctCount;

    if (isCorrect) {
      nextStreak = streak + 1;
      nextMaxStreak = Math.max(maxStreak, nextStreak);
      const mult = streakMultiplier(nextStreak);
      const speedBonus = elapsedMs < (currentQ.timeLimitSec * 1000) / 2 ? 10 : 0;
      const dmg = 20 * mult + speedBonus;

      nextBossHp = Math.max(0, bossHp - dmg);
      nextScore = score + dmg;
      nextCorrect = correctCount + 1;

      setBossHp(nextBossHp);
      setStreak(nextStreak);
      setMaxStreak(nextMaxStreak);
      setScore(nextScore);
      setCorrectCount(nextCorrect);
      setSpriteState("hit");
      sfx.hit(mult);
      setPopup({
        id: Date.now(),
        text: mult > 1 ? `-${dmg} (${mult}x COMBO!)` : `-${dmg}`,
        color: mult > 1 ? "text-amber-300" : "text-emerald-300",
      });
    } else {
      nextStreak = 0;
      nextPlayerHp = Math.max(0, playerHp - bossAttack);
      setStreak(0);
      setPlayerHp(nextPlayerHp);
      setSpriteState("attack");
      sfx.miss();
      setPopup({
        id: Date.now(),
        text: choice === "" ? `TIME UP! -${bossAttack} HP` : `${battle.boss?.specialAttack ?? "HIT"}! -${bossAttack} HP`,
        color: "text-rose-400",
      });
    }

    window.setTimeout(() => {
      setSpriteState("idle");
      setSelectedChoice(null);
      setLocked(false);

      // End conditions: Boss defeated, player knocked out, or out of questions
      if (battle.mode === "boss" && nextBossHp <= 0) {
        finishRun(true, nextScore, nextCorrect, nextMaxStreak);
        return;
      }
      if (nextPlayerHp <= 0) {
        finishRun(false, nextScore, nextCorrect, nextMaxStreak);
        return;
      }
      if (qIdx + 1 >= battle.questions.length) {
        const won = battle.mode === "boss" ? nextBossHp <= 0 : nextCorrect >= Math.ceil(battle.questions.length * 0.6);
        finishRun(won, nextScore, nextCorrect, nextMaxStreak);
        return;
      }
      setQIdx(qIdx + 1);
    }, 650);
  }

  const toggleSound = () => {
    sfx.enabled = !sfx.enabled;
    setSoundOn(sfx.enabled);
  };

  if (finished) {
    return (
      <div className="min-h-dvh flex flex-col items-center justify-center p-5 safe-top safe-bottom">
        <div className="w-full max-w-md rounded-3xl bg-slate-900 border border-slate-700 p-6 text-center shadow-2xl space-y-5">
          <div className="text-4xl">{finished.won ? "🏆" : "💀"}</div>
          <div>
            <h2 className={`text-2xl font-extrabold ${finished.won ? "text-emerald-400" : "text-rose-400"}`}>
              {finished.won ? "Victory!" : "Defeated"}
            </h2>
            <p className="text-slate-400 text-sm mt-1">
              {battle.boss ? `${battle.boss.name} — ${battle.boss.title}` : `Seed: ${battle.seed}`}
            </p>
          </div>

          <div className="grid grid-cols-3 gap-2 text-center">
            <div className="rounded-xl bg-slate-800/90 p-3 border border-slate-700">
              <div className="text-xs text-slate-400">Correct</div>
              <div className="text-lg font-bold text-white">{correctCount}/{battle.questions.length}</div>
            </div>
            <div className="rounded-xl bg-slate-800/90 p-3 border border-slate-700">
              <div className="text-xs text-slate-400">Max Streak</div>
              <div className="text-lg font-bold text-amber-300">{maxStreak}x</div>
            </div>
            <div className="rounded-xl bg-slate-800/90 p-3 border border-slate-700">
              <div className="text-xs text-slate-400">XP Earned</div>
              <div className="text-lg font-bold text-indigo-300">+{finished.xpEarned}</div>
            </div>
          </div>

          {battle.mode === "duel" && (
            <div className="text-left rounded-2xl bg-slate-950/70 border border-slate-800 p-3 space-y-2">
              <div className="flex items-center justify-between text-xs text-slate-400">
                <span>1v1 Duel Code</span>
                <span className="font-mono font-bold text-amber-300">{battle.seed}</span>
              </div>
              {duelBoard.map((entry, idx) => (
                <div key={`${entry.playerId}-${idx}`} className="flex items-center justify-between text-sm py-1 border-t border-slate-800">
                  <span className="font-semibold text-white">#{idx + 1} {entry.playerName || entry.playerId}</span>
                  <span className="text-slate-300">
                    {entry.correctCount}/{entry.totalQuestions} · {(entry.durationMs / 1000).toFixed(1)}s
                  </span>
                </div>
              ))}
            </div>
          )}

          <button
            onClick={() => onExit(true)}
            className="w-full py-3.5 rounded-2xl bg-indigo-500 hover:bg-indigo-400 active:scale-[0.98] font-bold text-white transition"
          >
            Back to Map
          </button>
        </div>
      </div>
    );
  }

  const bossPct = Math.round((bossHp / bossMaxHp) * 100);
  const playerPct = Math.round((playerHp / battle.playerMaxHp) * 100);
  const timerPct = Math.round((timeLeftMs / (currentQ.timeLimitSec * 1000)) * 100);
  const mult = streakMultiplier(streak);

  return (
    <div className="min-h-dvh max-w-md mx-auto flex flex-col justify-between p-4 safe-top safe-bottom">
      {/* Top Bar */}
      <div className="flex items-center justify-between">
        <button
          onClick={() => onExit(false)}
          className="px-3 py-1.5 rounded-xl bg-slate-800 border border-slate-700 text-sm font-semibold text-slate-200"
        >
          ← Retreat
        </button>
        <div className="text-xs font-mono text-slate-400">
          Q {qIdx + 1}/{battle.questions.length} · {battle.seed}
        </div>
        <button
          onClick={toggleSound}
          className="px-3 py-1.5 rounded-xl bg-slate-800 border border-slate-700 text-sm font-semibold text-slate-200"
        >
          {soundOn ? "🔊" : "🔇"}
        </button>
      </div>

      {/* Boss Stage */}
      <div className="relative flex flex-col items-center my-3">
        <div className="w-full mb-2">
          <div className="flex justify-between text-xs font-bold mb-1">
            <span className="text-white">{battle.boss ? `${battle.boss.name} · ${battle.boss.title}` : `Grade ${battle.grade} ${battle.mode.toUpperCase()}`}</span>
            <span className="text-rose-300">{bossHp} / {bossMaxHp} HP</span>
          </div>
          <div className="h-3 rounded-full bg-slate-800 overflow-hidden border border-slate-700">
            <div className="h-full bg-gradient-to-r from-rose-500 to-orange-400 transition-all duration-300" style={{ width: `${bossPct}%` }} />
          </div>
        </div>

        <div className="relative py-2">
          <MonsterSprite spriteKey={battle.boss?.spriteKey} state={spriteState} size={148} />
          {popup && (
            <div key={popup.id} className={`anim-float absolute -top-2 left-1/2 -translate-x-1/2 whitespace-nowrap text-xl font-black drop-shadow ${popup.color}`}>
              {popup.text}
            </div>
          )}
        </div>

        {/* Streak & Player HP */}
        <div className="w-full mt-2 space-y-2">
          <div className="flex items-center justify-between text-xs font-bold">
            <span className="text-emerald-300">{playerName}: {playerHp}/{battle.playerMaxHp} HP</span>
            <span className={`px-2 py-0.5 rounded-full ${mult > 1 ? "bg-amber-500/20 text-amber-300 border border-amber-400/40" : "text-slate-400"}`}>
              Streak {streak} {mult > 1 ? `· ${mult}x DMG` : ""}
            </span>
          </div>
          <div className="h-2.5 rounded-full bg-slate-800 overflow-hidden border border-slate-700">
            <div className="h-full bg-gradient-to-r from-emerald-500 to-teal-400 transition-all duration-300" style={{ width: `${playerPct}%` }} />
          </div>
        </div>
      </div>

      {/* Question + Timer + High-Contrast Choices */}
      <div className="space-y-3">
        <div className="h-2 rounded-full bg-slate-800 overflow-hidden">
          <div
            className={`h-full transition-all duration-75 ${timerPct < 30 ? "bg-rose-500" : "bg-sky-400"}`}
            style={{ width: `${timerPct}%` }}
          />
        </div>

        <div className="rounded-2xl bg-slate-900 border border-slate-700 px-4 py-5 text-center shadow-lg">
          <div className="text-xs uppercase tracking-wider text-slate-400 mb-1">
            Grade {currentQ.grade} · {currentQ.topic}
          </div>
          <div className="text-3xl font-extrabold text-white tracking-tight">
            {currentQ.prompt}
          </div>
        </div>

        <div className="grid grid-cols-2 gap-3">
          {currentQ.choices.map((choice) => {
            const isPicked = selectedChoice === choice;
            const isRight = locked && choice === currentQ.answer;
            const isWrongPick = locked && isPicked && choice !== currentQ.answer;

            let btnStyle = "bg-slate-800 border-slate-600 text-white active:bg-indigo-600 active:border-indigo-400";
            if (isRight) btnStyle = "bg-emerald-600 border-emerald-400 text-white";
            else if (isWrongPick) btnStyle = "bg-rose-600 border-rose-400 text-white";

            return (
              <button
                key={choice}
                disabled={locked}
                onClick={() => handleAnswer(choice)}
                className={`py-4 px-3 rounded-2xl border-2 text-2xl font-extrabold shadow-md transition active:scale-[0.97] ${btnStyle}`}
              >
                {choice}
              </button>
            );
          })}
        </div>
      </div>
    </div>
  );
}
