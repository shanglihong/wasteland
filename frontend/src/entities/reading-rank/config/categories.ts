import type { ReadingRankCategoryConfig } from '../model/types';

export const READING_RANK_CATEGORIES: readonly ReadingRankCategoryConfig[] = [
  { id: 'rising', label: '飙升' },
  { id: 'hot-search', label: '热搜' },
  { id: 'new-books', label: '新书' },
] as const;

export const DEFAULT_READING_RANK_CATEGORY_ID = READING_RANK_CATEGORIES[0].id;
