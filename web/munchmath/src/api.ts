import type { Level, PlayerStats, World, WorldID } from "./types";

async function json<T>(res: Response): Promise<T> {
  if (!res.ok) {
    const body = await res.json().catch(() => ({}));
    throw new Error(body.error || `Request failed (${res.status})`);
  }
  return res.json();
}

export const api = {
  getWorlds: () =>
    fetch("/api/munchmath/worlds").then((r) => json<{ worlds: World[] }>(r)),

  getLevel: (worldId: WorldID, levelNum: number) =>
    fetch(`/api/munchmath/worlds/${worldId}/levels/${levelNum}`).then((r) => json<Level>(r)),

  getDaily: () =>
    fetch("/api/munchmath/daily").then((r) => json<Level>(r)),

  completeLevel: (payload: {
    playerId: string;
    worldId: WorldID;
    levelNum: number;
    seed: string;
    isDaily: boolean;
    moves: number;
    durationMs: number;
  }) =>
    fetch("/api/munchmath/levels/complete", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload),
    }).then((r) => json<{ saved: boolean; stars: number; xpEarned: number }>(r)),

  getPlayerStats: (playerId: string) =>
    fetch(`/api/munchmath/players/${encodeURIComponent(playerId)}/stats`).then((r) =>
      json<PlayerStats>(r)
    ),
};
