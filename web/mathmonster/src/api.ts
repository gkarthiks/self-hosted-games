import type { Battle, BattleMode, BattleResult, Boss, DuelEntry, PlayerStats, Realm, Topic } from "./types";

async function json<T>(res: Response): Promise<T> {
  if (!res.ok) {
    const body = await res.json().catch(() => ({}));
    throw new Error(body.error || `Request failed (${res.status})`);
  }
  return res.json();
}

export const api = {
  getRealms: () =>
    fetch("/api/mathmonster/realms").then((r) => json<{ realms: Realm[]; bosses: Boss[] }>(r)),

  startBoss: (bossId: string, seed?: string) =>
    fetch("/api/mathmonster/battles/boss", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ bossId, seed }),
    }).then((r) => json<Battle>(r)),

  startArena: (mode: BattleMode, grade: number, topic: Topic, count: number, seed?: string) =>
    fetch("/api/mathmonster/battles/arena", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ mode, grade, topic, count, seed }),
    }).then((r) => json<Battle>(r)),

  startDaily: (grade: number) =>
    fetch(`/api/mathmonster/battles/daily?grade=${grade}`).then((r) => json<Battle>(r)),

  completeBattle: (result: BattleResult) =>
    fetch("/api/mathmonster/battles/complete", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(result),
    }).then((r) => json<{ saved: boolean; xpEarned: number }>(r)),

  getDuelLeaderboard: (seed: string) =>
    fetch(`/api/mathmonster/duels/${encodeURIComponent(seed)}`).then((r) =>
      json<{ seed: string; entries: DuelEntry[] }>(r)
    ),

  getPlayerStats: (playerId: string) =>
    fetch(`/api/mathmonster/players/${encodeURIComponent(playerId)}/stats`).then((r) =>
      json<PlayerStats>(r)
    ),
};
