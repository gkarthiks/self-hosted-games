export type Grade = "prek" | "k" | "1" | "2" | "3" | "4" | "5";
export type Subject = "math" | "english";
export type Mode = "bubble" | "feed" | "race";

export interface Profile {
  id: string;
  name: string;
  age: number;
  has_pin: boolean;
  avatar_color: string;
  created_at: string;
}

export interface Critter {
  id: string;
  name: string;
  emoji: string;
  color: string;
  cost: number;
}

export interface World {
  grade: Grade;
  label: string;
  ageBand: string;
  mathSkill: string;
  englishSkill: string;
  color: string;
}

export interface Question {
  index: number;
  prompt: string;
  speak?: string;
  visual?: string;
  answer: string;
  choices: string[];
  hint?: string;
  subject: Subject;
  grade: Grade;
}

export interface Session {
  grade: Grade;
  subject: Subject;
  mode: Mode;
  seed: string;
  questions: Question[];
}

export interface GradeMastery {
  grade: Grade;
  subject: Subject;
  plays: number;
  stars: number;
  bestPct: number;
}

export interface PlayerStats {
  playerId: string;
  coins: number;
  totalStars: number;
  totalXp: number;
  rank: string;
  streakDays: number;
  activeCritter: string;
  unlockedCritters: string[];
  mastery: GradeMastery[];
}
