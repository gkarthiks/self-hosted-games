import type { Cabinet, CabinetInfo, GamePayload, Grade, LeaderboardEntry, PlayerStats, Profile } from "./types";

async function request<T>(url: string, init?: RequestInit): Promise<T> {
  const res = await fetch(url, {
    credentials: "include",
    headers: { "Content-Type": "application/json", ...(init?.headers ?? {}) },
    ...init,
  });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error(data.error || `Request failed (${res.status})`);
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

  getCatalog: () => request<{ grades: Grade[]; cabinets: CabinetInfo[] }>("/api/gradearcade/catalog"),
  play: (grade: Grade, cabinet: Cabinet) => request<GamePayload>(`/api/gradearcade/play?grade=${grade}&cabinet=${cabinet}`),
  complete: (body: { grade: Grade; cabinet: Cabinet; score: number; durationMs: number }) =>
    request<{ saved: boolean; isNewBest: boolean; xpEarned: number }>("/api/gradearcade/complete", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  getStats: () => request<PlayerStats>("/api/gradearcade/stats"),
  getLeaderboard: (grade: Grade, cabinet: Cabinet) =>
    request<{ entries: LeaderboardEntry[] }>(`/api/gradearcade/leaderboard?grade=${grade}&cabinet=${cabinet}`),
};
