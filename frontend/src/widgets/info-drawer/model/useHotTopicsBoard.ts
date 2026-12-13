import {
  DEFAULT_HOT_TOPIC_CATEGORY_ID,
  HOT_TOPIC_CATEGORIES,
  SEED_HOT_TOPIC_BATCHES,
  type HotTopicCategoryConfig,
  type HotTopicCategoryId,
  type HotTopicItem,
} from '@/entities/hot-topics';
import {
  useCategorizedBoard,
  type CategorizedBoardState,
} from './useCategorizedBoard';

function formatHotTopicsRefreshedAt(timeLabel: string): string {
  return timeLabel;
}

export type HotTopicsBoardState = CategorizedBoardState<
  HotTopicCategoryId,
  HotTopicCategoryConfig,
  HotTopicItem
>;

export function useHotTopicsBoard(): HotTopicsBoardState {
  return useCategorizedBoard({
    categories: HOT_TOPIC_CATEGORIES,
    defaultCategoryId: DEFAULT_HOT_TOPIC_CATEGORY_ID,
    batches: SEED_HOT_TOPIC_BATCHES,
    fallbackUpdatedAtLabel: '刚刚更新',
    formatRefreshedAtLabel: formatHotTopicsRefreshedAt,
  });
}
