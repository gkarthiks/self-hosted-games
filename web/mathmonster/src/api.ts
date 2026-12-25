import type { Battle, BattleMode, BattleResult, Boss, DuelEntry, PlayerStats, Profile, Realm, Topic } from "./types";

async function request<T>(url: string, init?: RequestInit): Promise<T> {
  const res = await fetch(url, {
    credentials: "include",
    headers: { "Content-Type": "application/json", ...(init?.headers ?? {}) },
    ...init,
  });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    throw new Error(data.error || `Request failed (${res.status})`);
  }
  return data as T;
}

export const api = {
  me: () => request<Profile>("/api/me"),
  listProfiles: () => request<Profile[]>("/api/profiles"),
  createProfile: (body: { name: string; age: number; pin?: string; avatar_color: string }) =>
    request<Profile>("/api/profiles", { method: "POST", body: JSON.stringify(body) }),
  selectProfile: (id: string, pin?: string) =>
    request<Profile>(`/api/profiles/${id}/select`, { method: "POST", body: JSON.stringify({ pin: pin ?? "" }) }),
  logout: () => request<{ ok: boolean }>("/api/profiles/logout", { method: "POST" }),

  getRealms: () => request<{ realms: Realm[]; bosses: Boss[] }>("/api/mathmonster/realms"),

  startBoss: (bossId: string, seed?: string) =>
    request<Battle>("/api/mathmonster/battles/boss", {
      method: "POST",
      body: JSON.stringify({ bossId, seed }),
    }),

  startArena: (mode: BattleMode, grade: number, topic: Topic, count: number, seed?: string) =>
    request<Battle>("/api/mathmonster/battles/arena", {
      method: "POST",
      body: JSON.stringify({ mode, grade, topic, count, seed }),
    }),

  startDaily: (grade: number) => request<Battle>(`/api/mathmonster/battles/daily?grade=${grade}`),

  completeBattle: (result: BattleResult) =>
    request<{ saved: boolean; xpEarned: number }>("/api/mathmonster/battles/complete", {
      method: "POST",
      body: JSON.stringify(result),
    }),

  getDuelLeaderboard: (seed: string) =>
    request<{ seed: string; entries: DuelEntry[] }>(`/api/mathmonster/duels/${encodeURIComponent(seed)}`),

  getStats: () => request<PlayerStats>("/api/mathmonster/stats"),
};
