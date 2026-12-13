import { useCallback, useEffect, useMemo, useRef, useState } from 'react';

const REFRESH_DELAY_MS = 360;

function formatCurrentTime(): string {
  const now = new Date();
  const hours = String(now.getHours()).padStart(2, '0');
  const minutes = String(now.getMinutes()).padStart(2, '0');
  return `${hours}:${minutes}`;
}

export interface CategorizedBoardBatch<TItem> {
  updatedAtLabel: string;
  items: readonly TItem[];
}

export interface UseCategorizedBoardOptions<
  TCategoryId extends string,
  TCategory extends { id: TCategoryId },
  TItem extends { categoryId: TCategoryId },
> {
  categories: readonly TCategory[];
  defaultCategoryId: TCategoryId;
  batches: readonly CategorizedBoardBatch<TItem>[];
  fallbackUpdatedAtLabel: string;
  formatRefreshedAtLabel: (timeLabel: string) => string;
}

export interface CategorizedBoardState<
  TCategoryId extends string,
  TCategory extends { id: TCategoryId },
  TItem extends { categoryId: TCategoryId },
> {
  categories: readonly TCategory[];
  activeCategoryId: TCategoryId;
  activeCategory: TCategory;
  items: readonly TItem[];
  updatedAtLabel: string;
  isRefreshing: boolean;
  selectCategory: (categoryId: TCategoryId) => void;
  refresh: () => void;
}

/**
 * 通用分类榜单状态机：统一管理子分类切换、批次轮转刷新与卸载清理
 */
export function useCategorizedBoard<
  TCategoryId extends string,
  TCategory extends { id: TCategoryId },
  TItem extends { categoryId: TCategoryId },
>({
  categories,
  defaultCategoryId,
  batches,
  fallbackUpdatedAtLabel,
  formatRefreshedAtLabel,
}: UseCategorizedBoardOptions<TCategoryId, TCategory, TItem>): CategorizedBoardState<
  TCategoryId,
  TCategory,
  TItem
> {
  const [activeCategoryId, setActiveCategoryId] =
    useState<TCategoryId>(defaultCategoryId);
  const [batchIndex, setBatchIndex] = useState(0);
  const [updatedAtLabel, setUpdatedAtLabel] = useState(
    () => batches[0]?.updatedAtLabel ?? fallbackUpdatedAtLabel,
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
      categories.find((category) => category.id === activeCategoryId) ??
      categories[0],
    [categories, activeCategoryId],
  );

  const items = useMemo(() => {
    const batch = batches[batchIndex] ?? batches[0];
    if (!batch) {
      return [];
    }
    return batch.items.filter((item) => item.categoryId === activeCategoryId);
  }, [batches, activeCategoryId, batchIndex]);

  const selectCategory = useCallback((categoryId: TCategoryId) => {
    setActiveCategoryId(categoryId);
  }, []);

  const refresh = useCallback(() => {
    if (isRefreshing || batches.length === 0) {
      return;
    }

    setIsRefreshing(true);
    refreshTimerRef.current = window.setTimeout(() => {
      setBatchIndex((prev) => (prev + 1) % batches.length);
      setUpdatedAtLabel(formatRefreshedAtLabel(formatCurrentTime()));
      setIsRefreshing(false);
      refreshTimerRef.current = null;
    }, REFRESH_DELAY_MS);
  }, [batches.length, formatRefreshedAtLabel, isRefreshing]);

  return {
    categories,
    activeCategoryId,
    activeCategory,
    items,
    updatedAtLabel,
    isRefreshing,
    selectCategory,
    refresh,
  };
}
