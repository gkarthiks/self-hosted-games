import type { CabinItem, Island, Pet, PlayerStats, Profile } from "./types";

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

  getMap: () => request<{ islands: Island[]; pets: Pet[]; cabinItems: CabinItem[] }>("/api/hatchisland/map"),
  completeLesson: (lessonId: string, stars: number) =>
    request<{ saved: boolean; eggsEarned: number; xpEarned: number }>("/api/hatchisland/lessons/complete", {
      method: "POST",
      body: JSON.stringify({ lessonId, stars }),
    }),
  hatchPet: (petId: string) =>
    request<{ hatched: string; goldenEggs: number }>("/api/hatchisland/pets/hatch", {
      method: "POST",
      body: JSON.stringify({ petId }),
    }),
  buyCabin: (itemId: string) =>
    request<{ bought: string; goldenEggs: number }>("/api/hatchisland/cabin/buy", {
      method: "POST",
      body: JSON.stringify({ itemId }),
    }),
  getStats: () => request<PlayerStats>("/api/hatchisland/stats"),
};
