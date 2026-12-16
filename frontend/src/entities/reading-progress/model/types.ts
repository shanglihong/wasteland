export type StagnationLevel = 'active' | 'gentle' | 'stagnant';

export interface ReadingProgressItem {
  bookId: string;
  title: string;
  author?: string;
  progress: number;
  lastReadAt: string;
  url: string;
}

export interface ReadingProgressSnapshot {
  updatedAt: string;
  items: readonly ReadingProgressItem[];
}

export interface StagnationInfo {
  level: StagnationLevel;
  label: string;
  needsNudge: boolean;
}

export const READING_PROGRESS_ERROR_CODES = {
  WEREAD_UNBOUND: 'READING_WEREAD_UNBOUND',
  WEREAD_KEY_INVALID: 'READING_WEREAD_KEY_INVALID',
  PROGRESS_UNAVAILABLE: 'READING_PROGRESS_UNAVAILABLE',
} as const;
