export interface Profile {
  id: string;
  name: string;
  age: number;
  has_pin: boolean;
  avatar_color: string;
  created_at: string;
}

export type WorldID =
  | "meadow-munch"
  | "cavern-balance"
  | "factory-stacks"
  | "crystal-splits";

export interface World {
  id: WorldID;
  name: string;
  subtitle: string;
  description: string;
  themeColor: string;
  levelCount: number;
  xpPerLevel: number;
}

export interface Rect {
  x: number;
  y: number;
  w: number;
  h: number;
}

export interface Point {
  x: number;
  y: number;
}

export interface Block {
  id: string;
  num: number;
  den: number;
  label: string;
  color: string;
  widthUnits: number;
  spawn: Point;
}

export interface Tray {
  rect: Rect;
  targetNum: number;
  targetDen: number;
  targetLabel: string;
  widthUnits: number;
  maxSlots: number;
}

export interface Gate {
  rect: Rect;
  hinge: Point;
  wireTo: Point;
}

export interface Portal {
  center: Point;
  radius: number;
}

export interface Level {
  worldId: WorldID;
  levelNum: number;
  seed: string;
  stageWidth: number;
  stageHeight: number;
  hint: string;
  xpReward: number;
  platforms: Rect[];
  tray: Tray;
  gate: Gate;
  monsterSpawn: Point;
  portal: Portal;
  blocks: Block[];
}

export interface LevelClear {
  worldId: WorldID;
  levelNum: number;
  stars: number;
  bestTimeMs: number;
  clears: number;
}

export interface PlayerStats {
  playerId: string;
  totalXp: number;
  rank: string;
  dailyStreak: number;
  bestDailyStreak: number;
  totalStars: number;
  clears: LevelClear[];
}
