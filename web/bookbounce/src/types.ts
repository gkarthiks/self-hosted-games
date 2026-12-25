export type Grade = "prek" | "k" | "1" | "2" | "3" | "4" | "5";
export type Subject = "math" | "english";

export interface Profile {
  id: string;
  name: string;
  age: number;
  has_pin: boolean;
  avatar_color: string;
  created_at: string;
}

export interface BookPanel {
  sceneEmoji: string;
  bgColor: string;
  caption: string;
  speech?: string;
}

export interface QuizQ {
  prompt: string;
  choices: string[];
  answer: string;
}

export interface BookSummary {
  id: string;
  grade: Grade;
  title: string;
  genre: string;
  coverBg: string;
  emoji: string;
  panelCount: number;
}

export interface Book extends BookSummary {
  panels: BookPanel[];
  quiz: QuizQ[];
}

export interface HopperRound {
  prompt: string;
  answer: string;
  lanes: string[];
}

export interface BookReadRow {
  bookId: string;
  grade: Grade;
  quizScore: number;
  reads: number;
}

export interface PlayerStats {
  playerId: string;
  booksRead: number;
  arcadeBest: number;
  totalXp: number;
  streakDays: number;
  bookReads: BookReadRow[];
}
