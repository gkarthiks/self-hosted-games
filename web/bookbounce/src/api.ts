import type { Book, BookSummary, Grade, HopperRound, PlayerStats, Profile, Subject } from "./types";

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

  getCatalog: () => request<{ grades: Grade[]; books: BookSummary[] }>("/api/bookbounce/catalog"),
  getBook: (id: string) => request<Book>(`/api/bookbounce/books/${id}`),
  getHopper: (grade: Grade, subject: Subject) =>
    request<{ grade: Grade; subject: Subject; rounds: HopperRound[] }>(`/api/bookbounce/hopper?grade=${grade}&subject=${subject}`),
  completeBook: (bookId: string, quizScore: number) =>
    request<{ saved: boolean; xpEarned: number }>("/api/bookbounce/books/complete", {
      method: "POST",
      body: JSON.stringify({ bookId, quizScore }),
    }),
  completeArcade: (body: { grade: Grade; subject: Subject; score: number; caught: number; durationMs: number }) =>
    request<{ saved: boolean; isNewBest: boolean; xpEarned: number }>("/api/bookbounce/arcade/complete", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  getStats: () => request<PlayerStats>("/api/bookbounce/stats"),
};
