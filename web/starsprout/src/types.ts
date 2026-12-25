export type Grade = "prek" | "k" | "1" | "2" | "3" | "4" | "5";
export type Kind = "phonics" | "story" | "math";

export interface Profile {
  id: string;
  name: string;
  age: number;
  has_pin: boolean;
  avatar_color: string;
  created_at: string;
}

export interface Step {
  title: string;
  speak: string;
  visual?: string;
  text: string;
  choices?: string[];
  answer?: string;
  hint?: string;
}

export interface ActivitySummary {
  id: string;
  grade: Grade;
  kind: Kind;
  title: string;
  subtitle: string;
  emoji: string;
  color: string;
  flowerEmoji: string;
  stepCount: number;
}

export interface Activity extends ActivitySummary {
  steps: Step[];
}

export interface ClearRow {
  activityId: string;
  grade: Grade;
  kind: Kind;
  blooms: number;
}

export interface PlayerStats {
  playerId: string;
  starsPlanted: number;
  storiesRead: number;
  totalXp: number;
  streakDays: number;
  clears: ClearRow[];
}
