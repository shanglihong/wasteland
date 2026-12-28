import type { BookCoverTone, ShelfTagTone } from '../model/types';

const BOOK_COVER_TONES: readonly BookCoverTone[] = [
  'ocean',
  'slate',
  'indigo',
  'amber',
  'teal',
];

const SHELF_TAG_TONES: readonly ShelfTagTone[] = [
  'ocean',
  'amber',
  'indigo',
  'emerald',
  'rose',
  'cyan',
];

function pickToneBySeed<T extends string>(
  seed: string,
  tones: readonly T[],
  fallback: T,
): T {
  let hash = 0;
  for (let index = 0; index < seed.length; index += 1) {
    hash = (hash * 31 + seed.charCodeAt(index)) >>> 0;
  }
  return tones[hash % tones.length] ?? fallback;
}

export function deriveBookCoverTone(seed: string): BookCoverTone {
  return pickToneBySeed(seed, BOOK_COVER_TONES, 'ocean');
}

export function deriveShelfTagTone(seed: string): ShelfTagTone {
  return pickToneBySeed(seed, SHELF_TAG_TONES, 'ocean');
}
