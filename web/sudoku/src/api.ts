import type { Difficulty, GameSession, GridSize, HintResponse, LeaderboardEntry, Profile, StatRow } from './types';

async function request<T>(url: string, init?: RequestInit): Promise<T> {
  const res = await fetch(url, {
    credentials: 'include',
    headers: { 'Content-Type': 'application/json', ...(init?.headers ?? {}) },
    ...init,
  });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    throw new Error(data.error || `Request failed (${res.status})`);
  }
  return data as T;
}

export const api = {
  me: () => request<Profile>('/api/me'),
  listProfiles: () => request<Profile[]>('/api/profiles'),
  createProfile: (body: { name: string; age: number; pin?: string; avatar_color: string }) =>
    request<Profile>('/api/profiles', { method: 'POST', body: JSON.stringify(body) }),
  selectProfile: (id: string, pin?: string) =>
    request<Profile>(`/api/profiles/${id}/select`, { method: 'POST', body: JSON.stringify({ pin: pin ?? '' }) }),
  logout: () => request<{ ok: boolean }>('/api/profiles/logout', { method: 'POST' }),

  getActiveGame: () => request<GameSession>('/api/sudoku/games/active'),
  startGame: (grid_size: GridSize, difficulty: Difficulty) =>
    request<GameSession>('/api/sudoku/games', { method: 'POST', body: JSON.stringify({ grid_size, difficulty }) }),
  saveProgress: (
    id: string,
    body: { current_grid: number[]; notes: Record<string, number[]>; elapsed_seconds: number; mistakes_count: number }
  ) => request<{ status: string; completed_at?: string }>(`/api/sudoku/games/${id}`, { method: 'PATCH', body: JSON.stringify(body) }),
  requestHint: (id: string, current_grid: number[]) =>
    request<HintResponse>(`/api/sudoku/games/${id}/hint`, { method: 'POST', body: JSON.stringify({ current_grid }) }),
  getStats: () => request<StatRow[]>('/api/sudoku/stats'),
  getLeaderboard: (grid_size: GridSize, difficulty: Difficulty) =>
    request<LeaderboardEntry[]>(`/api/sudoku/leaderboard?grid_size=${grid_size}&difficulty=${difficulty}`),
};
