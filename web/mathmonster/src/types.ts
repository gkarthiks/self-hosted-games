export interface Profile {
  id: string;
  name: string;
  age: number;
  has_pin: boolean;
  avatar_color: string;
  created_at: string;
}

export type Topic =
  | "all"
  | "addition"
  | "subtraction"
  | "multiplication"
  | "division"
  | "fractions"
  | "decimals"
  | "algebra";

export type BattleMode = "boss" | "arena" | "daily" | "duel";

export interface Realm {
  id: string;
  name: string;
  description: string;
  minGrade: number;
  maxGrade: number;
  themeColor: string;
  topics: Topic[];
  bossIds: string[];
}

export interface Boss {
  id: string;
  realmId: string;
  name: string;
  title: string;
  spriteKey: string;
  grade: number;
  topics: Topic[];
  maxHp: number;
  attackDamage: number;
  specialAttack: string;
  timeLimitSec: number;
  questionCount: number;
  xpReward: number;
}

export interface Question {
  index: number;
  prompt: string;
  answer: string;
  choices: string[];
  topic: Topic;
  grade: number;
  timeLimitSec: number;
}

export interface Battle {
  mode: BattleMode;
  seed: string;
  grade: number;
  topic: Topic;
  boss?: Boss;
  playerMaxHp: number;
  timeLimitSec: number;
  questions: Question[];
}

export interface BattleResult {
  mode: BattleMode;
  seed: string;
  bossId?: string;
  grade: number;
  topic: Topic;
  won: boolean;
  score: number;
  maxStreak: number;
  correctCount: number;
  totalQuestions: number;
  durationMs: number;
}

export interface Trophy {
  bossId: string;
  wins: number;
  bestTimeMs: number;
  firstDefeatedAt: string;
}

export interface PlayerStats {
  playerId: string;
  totalXp: number;
  rank: string;
  dailyStreak: number;
  bestDailyStreak: number;
  trophies: Trophy[];
}

export interface DuelEntry {
  playerId: string;
  playerName?: string;
  won: boolean;
  score: number;
  correctCount: number;
  totalQuestions: number;
  maxStreak: number;
  durationMs: number;
  completedAt: string;
}
