import { formatSnapshotUpdatedAt } from '@/shared/lib';
import {
  DEFAULT_HOT_TOPIC_CATEGORY_ID,
  HOT_TOPIC_CATEGORIES,
  fetchHotTopics,
  type HotTopicCategoryConfig,
  type HotTopicCategoryId,
  type HotTopicItem,
} from '@/entities/hot-topics';
import {
  useSnapshotBoard,
  type SnapshotBoardState,
  type SnapshotUpdatedAtLabelParams,
} from './useSnapshotBoard';

export type HotTopicsBoardState = SnapshotBoardState<
  HotTopicCategoryId,
  HotTopicCategoryConfig,
  HotTopicItem
>;

function formatHotTopicsUpdatedAtLabel({
  snapshot,
  nowMs,
  isLoading,
  errorMessage,
}: SnapshotUpdatedAtLabelParams<
  HotTopicCategoryId,
  HotTopicCategoryConfig,
  HotTopicItem
>): string {
  if (snapshot) {
    return formatSnapshotUpdatedAt(snapshot.updatedAt, nowMs);
  }
  if (isLoading) {
    return '正在同步最新榜单';
  }
  if (errorMessage) {
    return '暂未获取到榜单';
  }
  return '等待更新';
}

export function useHotTopicsBoard(isEnabled: boolean): HotTopicsBoardState {
  return useSnapshotBoard({
    isEnabled,
    defaultCategories: HOT_TOPIC_CATEGORIES,
    defaultCategoryId: DEFAULT_HOT_TOPIC_CATEGORY_ID,
    fetchSnapshot: fetchHotTopics,
    fallbackErrorMessage: '加载热点榜单失败，请稍后重试',
    formatUpdatedAtLabel: formatHotTopicsUpdatedAtLabel,
  });
}
