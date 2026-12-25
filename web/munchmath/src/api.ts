import type { Level, PlayerStats, Profile, World, WorldID } from "./types";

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

  getWorlds: () => request<{ worlds: World[] }>("/api/munchmath/worlds"),

  getLevel: (worldId: WorldID, levelNum: number) =>
    request<Level>(`/api/munchmath/worlds/${worldId}/levels/${levelNum}`),

  getDaily: () => request<Level>("/api/munchmath/daily"),

  completeLevel: (payload: {
    worldId: WorldID;
    levelNum: number;
    seed: string;
    isDaily: boolean;
    moves: number;
    durationMs: number;
  }) =>
    request<{ saved: boolean; stars: number; xpEarned: number }>("/api/munchmath/levels/complete", {
      method: "POST",
      body: JSON.stringify(payload),
    }),

  getStats: () => request<PlayerStats>("/api/munchmath/stats"),
};
