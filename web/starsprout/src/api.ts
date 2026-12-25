import type { Activity, ActivitySummary, Grade, PlayerStats, Profile } from "./types";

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

  listActivities: (grade?: Grade) =>
    request<{ grades: Grade[]; activities: ActivitySummary[] }>(`/api/starsprout/activities${grade ? `?grade=${grade}` : ""}`),
  getActivity: (id: string) => request<Activity>(`/api/starsprout/activities/${id}`),
  completeActivity: (activityId: string) =>
    request<{ saved: boolean; xpEarned: number; flower: string }>("/api/starsprout/complete", {
      method: "POST",
      body: JSON.stringify({ activityId }),
    }),
  getStats: () => request<PlayerStats>("/api/starsprout/stats"),
};
