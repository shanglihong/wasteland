import type {
  RankSignalType,
  ReadingRankCategoryConfig,
  ReadingRankCategoryId,
} from '../model/types';

export const READING_RANK_CATEGORIES: readonly ReadingRankCategoryConfig[] = [
  { id: 'rising', label: '飙升' },
  { id: 'hot-search', label: '热搜' },
  { id: 'new-books', label: '新书' },
] as const;

export const DEFAULT_READING_RANK_CATEGORY_ID = READING_RANK_CATEGORIES[0].id;

export function isReadingRankCategoryId(
  value: unknown,
): value is ReadingRankCategoryId {
  return value === 'rising' || value === 'hot-search' || value === 'new-books';
}

export function isReadingRankSignalType(
  value: unknown,
): value is RankSignalType {
  return value === 'rising' || value === 'new' || value === 'hot';
}
