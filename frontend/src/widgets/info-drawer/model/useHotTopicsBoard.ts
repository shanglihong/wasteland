import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import {
  DEFAULT_HOT_TOPIC_CATEGORY_ID,
  HOT_TOPIC_CATEGORIES,
  SEED_HOT_TOPIC_BATCHES,
  type HotTopicCategoryConfig,
  type HotTopicCategoryId,
  type HotTopicItem,
} from '@/entities/hot-topics';

const REFRESH_DELAY_MS = 360;

function formatCurrentTimeLabel(): string {
  const now = new Date();
  const hours = String(now.getHours()).padStart(2, '0');
  const minutes = String(now.getMinutes()).padStart(2, '0');
  return `${hours}:${minutes}`;
}

export interface HotTopicsBoardState {
  categories: readonly HotTopicCategoryConfig[];
  activeCategoryId: HotTopicCategoryId;
  activeCategory: HotTopicCategoryConfig;
  items: readonly HotTopicItem[];
  updatedAtLabel: string;
  isRefreshing: boolean;
  selectCategory: (categoryId: HotTopicCategoryId) => void;
  refresh: () => void;
}

export function useHotTopicsBoard(): HotTopicsBoardState {
  const [activeCategoryId, setActiveCategoryId] = useState<HotTopicCategoryId>(
    DEFAULT_HOT_TOPIC_CATEGORY_ID,
  );
  const [batchIndex, setBatchIndex] = useState(0);
  const [updatedAtLabel, setUpdatedAtLabel] = useState(
    () => SEED_HOT_TOPIC_BATCHES[0]?.updatedAtLabel ?? '刚刚更新',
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
      HOT_TOPIC_CATEGORIES.find((cat) => cat.id === activeCategoryId) ??
      HOT_TOPIC_CATEGORIES[0],
    [activeCategoryId],
  );

  const items = useMemo(() => {
    const batch =
      SEED_HOT_TOPIC_BATCHES[batchIndex] ?? SEED_HOT_TOPIC_BATCHES[0];
    if (!batch) {
      return [];
    }
    return batch.items.filter((item) => item.categoryId === activeCategoryId);
  }, [activeCategoryId, batchIndex]);

  const selectCategory = useCallback((categoryId: HotTopicCategoryId) => {
    setActiveCategoryId(categoryId);
  }, []);

  const refresh = useCallback(() => {
    if (isRefreshing || SEED_HOT_TOPIC_BATCHES.length === 0) {
      return;
    }

    setIsRefreshing(true);
    refreshTimerRef.current = window.setTimeout(() => {
      setBatchIndex((prev) => (prev + 1) % SEED_HOT_TOPIC_BATCHES.length);
      setUpdatedAtLabel(formatCurrentTimeLabel());
      setIsRefreshing(false);
      refreshTimerRef.current = null;
    }, REFRESH_DELAY_MS);
  }, [isRefreshing]);

  return {
    categories: HOT_TOPIC_CATEGORIES,
    activeCategoryId,
    activeCategory,
    items,
    updatedAtLabel,
    isRefreshing,
    selectCategory,
    refresh,
  };
}
