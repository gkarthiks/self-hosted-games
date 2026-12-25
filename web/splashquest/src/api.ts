import type { Critter, Grade, Mode, PlayerStats, Profile, Session, Subject, World } from "./types";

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

  getWorlds: () => request<{ worlds: World[]; critters: Critter[] }>("/api/splashquest/worlds"),
  startSession: (grade: Grade, subject: Subject, mode: Mode, count = 8) =>
    request<Session>("/api/splashquest/session", { method: "POST", body: JSON.stringify({ grade, subject, mode, count }) }),
  completeSession: (body: { grade: Grade; subject: Subject; mode: Mode; correctCount: number; totalQuestions: number; durationMs: number }) =>
    request<{ saved: boolean; stars: number; coinsEarned: number; xpEarned: number }>("/api/splashquest/complete", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  selectCritter: (critterId: string) =>
    request<{ activeCritter: string; coins: number }>("/api/splashquest/critters/select", {
      method: "POST",
      body: JSON.stringify({ critterId }),
    }),
  getStats: () => request<PlayerStats>("/api/splashquest/stats"),
};
