import {
  DEFAULT_READING_RANK_CATEGORY_ID,
  READING_RANK_CATEGORIES,
  SEED_READING_RANK_BATCHES,
  type ReadingRankCategoryConfig,
  type ReadingRankCategoryId,
  type ReadingRankItem,
} from '@/entities/reading-rank';
import {
  useCategorizedBoard,
  type CategorizedBoardState,
} from './useCategorizedBoard';

function formatReadingRankRefreshedAt(timeLabel: string): string {
  return `微信读书 · ${timeLabel}`;
}

export type ReadingRankBoardState = CategorizedBoardState<
  ReadingRankCategoryId,
  ReadingRankCategoryConfig,
  ReadingRankItem
>;

export function useReadingRankBoard(): ReadingRankBoardState {
  return useCategorizedBoard({
    categories: READING_RANK_CATEGORIES,
    defaultCategoryId: DEFAULT_READING_RANK_CATEGORY_ID,
    batches: SEED_READING_RANK_BATCHES,
    fallbackUpdatedAtLabel: '微信读书',
    formatRefreshedAtLabel: formatReadingRankRefreshedAt,
  });
}
