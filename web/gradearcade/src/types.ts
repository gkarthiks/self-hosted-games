export type Grade = "prek" | "k" | "1" | "2" | "3" | "4" | "5";
export type Cabinet = "math_blast" | "word_scramble" | "memory_match" | "logic_seq";

export interface Profile {
  id: string;
  name: string;
  age: number;
  has_pin: boolean;
  avatar_color: string;
  created_at: string;
}

export interface CabinetInfo {
  id: Cabinet;
  title: string;
  description: string;
  emoji: string;
  color: string;
  subject: string;
}

export interface QuizItem {
  prompt: string;
  answer: string;
  choices?: string[];
  hint?: string;
}

export interface MemoryPair {
  left: string;
  right: string;
}

export interface GamePayload {
  grade: Grade;
  cabinet: Cabinet;
  items?: QuizItem[];
  pairs?: MemoryPair[];
}

export interface HighScoreRow {
  grade: Grade;
  cabinet: Cabinet;
  bestScore: number;
  plays: number;
}

export interface LeaderboardEntry {
  playerId: string;
  playerName: string;
  bestScore: number;
  plays: number;
}

export interface PlayerStats {
  playerId: string;
  totalScore: number;
  totalPlays: number;
  totalXp: number;
  streakDays: number;
  highScores: HighScoreRow[];
}
