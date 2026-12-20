export type GridSize = 4 | 6 | 9;
export type Difficulty = 'easy' | 'medium' | 'hard' | 'expert';

export interface Profile {
  id: string;
  name: string;
  age: number;
  has_pin: boolean;
  avatar_color: string;
  created_at: string;
}

export interface GameSession {
  id: string;
  grid_size: GridSize;
  difficulty: Difficulty;
  initial_grid: number[];
  current_grid: number[];
  solution_grid: number[];
  notes: Record<string, number[]>;
  elapsed_seconds: number;
  hints_used: number;
  hint_cooldown_seconds: number;
  mistakes_count: number;
  status: 'in_progress' | 'completed' | 'abandoned';
  completed_at?: string;
}

export interface HintResponse {
  hint: {
    type: 'fix_mistake' | 'reveal_cell';
    row: number;
    col: number;
    index: number;
    value: number;
    message: string;
  };
  hint_cooldown_seconds: number;
}

export interface LeaderboardEntry {
  profile_id: string;
  profile_name: string;
  avatar_color: string;
  grid_size: GridSize;
  difficulty: Difficulty;
  elapsed_seconds: number;
  hints_used: number;
  mistakes_count: number;
  completed_at: string;
}

export interface StatRow {
  grid_size: GridSize;
  difficulty: Difficulty;
  completed_count: number;
  best_seconds: number;
  avg_seconds: number;
}

export const DIFFICULTIES_BY_SIZE: Record<GridSize, Difficulty[]> = {
  4: ['easy', 'medium'],
  6: ['easy', 'medium', 'hard'],
  9: ['easy', 'medium', 'hard', 'expert'],
};

export function formatTime(seconds: number): string {
  const m = Math.floor(seconds / 60);
  const s = seconds % 60;
  return `${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`;
}
