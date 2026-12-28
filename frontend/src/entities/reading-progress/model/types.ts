export type StagnationLevel = 'active' | 'gentle' | 'stagnant';

export interface ReadingProgressItem {
  bookId: string;
  sourceBookId: string;
  title: string;
  author?: string;
  progress: number;
  lastReadAt?: string;
  url: string;
}

export interface ReadingProgressSnapshot {
  updatedAt?: string;
  items: readonly ReadingProgressItem[];
}

export interface StagnationInfo {
  level: StagnationLevel;
  label: string;
  needsNudge: boolean;
}

export const READING_PROGRESS_ERROR_CODES = {
  WEREAD_UNBOUND: 'READING_WEREAD_UNBOUND',
} as const;
