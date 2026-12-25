export type Grade = "prek" | "k" | "1" | "2" | "3" | "4" | "5";

export interface Profile {
  id: string;
  name: string;
  age: number;
  has_pin: boolean;
  avatar_color: string;
  created_at: string;
}

export interface Challenge {
  prompt: string;
  speak?: string;
  visual?: string;
  choices: string[];
  answer: string;
}

export interface Lesson {
  id: string;
  grade: Grade;
  nodeIndex: number;
  title: string;
  subject: string;
  emoji: string;
  eggsReward: number;
  challenges: Challenge[];
}

export interface Island {
  grade: Grade;
  name: string;
  color: string;
  emoji: string;
  lessons: Lesson[];
}

export interface Pet {
  id: string;
  name: string;
  emoji: string;
  rarity: string;
  cost: number;
}

export interface CabinItem {
  id: string;
  name: string;
  emoji: string;
  cost: number;
  slot: string;
}

export interface LessonClear {
  lessonId: string;
  grade: Grade;
  stars: number;
  clears: number;
}

export interface PlayerStats {
  playerId: string;
  goldenEggs: number;
  totalStars: number;
  totalXp: number;
  streakDays: number;
  clears: LessonClear[];
  pets: string[];
  cabinItems: string[];
}
