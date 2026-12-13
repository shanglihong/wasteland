export type StagnationLevel = 'active' | 'gentle' | 'stagnant';

export interface ReadingProgressItem {
  id: string;
  title: string;
  progress: number;
  daysSinceLastRead: number;
  url: string;
}

export interface StagnationInfo {
  level: StagnationLevel;
  label: string;
  needsNudge: boolean;
}
