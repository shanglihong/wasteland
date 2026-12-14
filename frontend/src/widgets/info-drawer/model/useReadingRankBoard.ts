import { formatSnapshotUpdatedAt } from '@/shared/lib';
import {
  DEFAULT_READING_RANK_CATEGORY_ID,
  READING_RANK_CATEGORIES,
  fetchReadingRanks,
  type ReadingRankCategoryConfig,
  type ReadingRankCategoryId,
  type ReadingRankItem,
} from '@/entities/reading-rank';
import {
  useSnapshotBoard,
  type SnapshotBoardState,
  type SnapshotUpdatedAtLabelParams,
} from './useSnapshotBoard';

export type ReadingRankBoardState = SnapshotBoardState<
  ReadingRankCategoryId,
  ReadingRankCategoryConfig,
  ReadingRankItem
>;

function formatReadingRankUpdatedAtLabel({
  snapshot,
  nowMs,
  isLoading,
  errorMessage,
}: SnapshotUpdatedAtLabelParams<
  ReadingRankCategoryId,
  ReadingRankCategoryConfig,
  ReadingRankItem
>): string {
  if (snapshot) {
    return `微信读书 · ${formatSnapshotUpdatedAt(snapshot.updatedAt, nowMs)}`;
  }
  if (isLoading) {
    return '正在同步微信读书榜单';
  }
  if (errorMessage) {
    return '暂未获取到阅读榜单';
  }
  return '微信读书 · 等待更新';
}

export function useReadingRankBoard(isEnabled: boolean): ReadingRankBoardState {
  return useSnapshotBoard({
    isEnabled,
    defaultCategories: READING_RANK_CATEGORIES,
    defaultCategoryId: DEFAULT_READING_RANK_CATEGORY_ID,
    fetchSnapshot: fetchReadingRanks,
    fallbackErrorMessage: '加载阅读榜单失败，请稍后重试',
    formatUpdatedAtLabel: formatReadingRankUpdatedAtLabel,
  });
}
