import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import {
  DEFAULT_READING_RANK_CATEGORY_ID,
  READING_RANK_CATEGORIES,
  SEED_READING_RANK_BATCHES,
  type ReadingRankCategoryConfig,
  type ReadingRankCategoryId,
  type ReadingRankItem,
} from '@/entities/reading-rank';

const REFRESH_DELAY_MS = 360;

function formatCurrentTimeLabel(): string {
  const now = new Date();
  const hours = String(now.getHours()).padStart(2, '0');
  const minutes = String(now.getMinutes()).padStart(2, '0');
  return `微信读书 · ${hours}:${minutes}`;
}

export interface ReadingRankBoardState {
  categories: readonly ReadingRankCategoryConfig[];
  activeCategoryId: ReadingRankCategoryId;
  activeCategory: ReadingRankCategoryConfig;
  items: readonly ReadingRankItem[];
  updatedAtLabel: string;
  isRefreshing: boolean;
  selectCategory: (categoryId: ReadingRankCategoryId) => void;
  refresh: () => void;
}

export function useReadingRankBoard(): ReadingRankBoardState {
  const [activeCategoryId, setActiveCategoryId] =
    useState<ReadingRankCategoryId>(DEFAULT_READING_RANK_CATEGORY_ID);
  const [batchIndex, setBatchIndex] = useState(0);
  const [updatedAtLabel, setUpdatedAtLabel] = useState(
    () => SEED_READING_RANK_BATCHES[0]?.updatedAtLabel ?? '微信读书',
  );
  const [isRefreshing, setIsRefreshing] = useState(false);

  const refreshTimerRef = useRef<number | null>(null);

  useEffect(() => {
    return () => {
      if (refreshTimerRef.current !== null) {
        window.clearTimeout(refreshTimerRef.current);
      }
    };
  }, []);

  const activeCategory = useMemo(
    () =>
      READING_RANK_CATEGORIES.find((cat) => cat.id === activeCategoryId) ??
      READING_RANK_CATEGORIES[0],
    [activeCategoryId],
  );

  const items = useMemo(() => {
    const batch =
      SEED_READING_RANK_BATCHES[batchIndex] ?? SEED_READING_RANK_BATCHES[0];
    if (!batch) {
      return [];
    }
    return batch.items.filter((item) => item.categoryId === activeCategoryId);
  }, [activeCategoryId, batchIndex]);

  const selectCategory = useCallback((categoryId: ReadingRankCategoryId) => {
    setActiveCategoryId(categoryId);
  }, []);

  const refresh = useCallback(() => {
    if (isRefreshing || SEED_READING_RANK_BATCHES.length === 0) {
      return;
    }

    setIsRefreshing(true);
    refreshTimerRef.current = window.setTimeout(() => {
      setBatchIndex((prev) => (prev + 1) % SEED_READING_RANK_BATCHES.length);
      setUpdatedAtLabel(formatCurrentTimeLabel());
      setIsRefreshing(false);
      refreshTimerRef.current = null;
    }, REFRESH_DELAY_MS);
  }, [isRefreshing]);

  return {
    categories: READING_RANK_CATEGORIES,
    activeCategoryId,
    activeCategory,
    items,
    updatedAtLabel,
    isRefreshing,
    selectCategory,
    refresh,
  };
}
