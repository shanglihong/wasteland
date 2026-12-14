import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { isApiError } from '@/shared/api';

const AUTO_REFRESH_STALE_MS = 2 * 60 * 1000;

export interface BoardSnapshotPayload<
  TCategoryId extends string,
  TCategory extends { id: TCategoryId },
  TItem extends { categoryId: TCategoryId },
> {
  updatedAt: string;
  categories: readonly TCategory[];
  items: readonly TItem[];
}

export interface SnapshotUpdatedAtLabelParams<
  TCategoryId extends string,
  TCategory extends { id: TCategoryId },
  TItem extends { categoryId: TCategoryId },
> {
  snapshot: BoardSnapshotPayload<TCategoryId, TCategory, TItem> | null;
  nowMs: number;
  isLoading: boolean;
  errorMessage: string | null;
}

export interface UseSnapshotBoardOptions<
  TCategoryId extends string,
  TCategory extends { id: TCategoryId },
  TItem extends { categoryId: TCategoryId },
> {
  isEnabled: boolean;
  defaultCategories: readonly TCategory[];
  defaultCategoryId: TCategoryId;
  fetchSnapshot: (
    signal: AbortSignal,
  ) => Promise<BoardSnapshotPayload<TCategoryId, TCategory, TItem>>;
  fallbackErrorMessage: string;
  formatUpdatedAtLabel: (
    params: SnapshotUpdatedAtLabelParams<TCategoryId, TCategory, TItem>,
  ) => string;
}

export interface SnapshotBoardState<
  TCategoryId extends string,
  TCategory extends { id: TCategoryId },
  TItem extends { categoryId: TCategoryId },
> {
  categories: readonly TCategory[];
  activeCategoryId: TCategoryId;
  activeCategory: TCategory;
  items: readonly TItem[];
  updatedAtLabel: string;
  nowMs: number;
  isLoading: boolean;
  isRefreshing: boolean;
  errorMessage: string | null;
  selectCategory: (categoryId: TCategoryId) => void;
  refresh: () => void;
}

function resolveErrorMessage(error: unknown, fallbackMessage: string): string {
  if (isApiError(error) && error.message) {
    return error.message;
  }
  return fallbackMessage;
}

/**
 * 通用远端快照榜单状态机：统一管理分类切换、按需拉取、保鲜窗口自动刷新、取消与防重入
 */
export function useSnapshotBoard<
  TCategoryId extends string,
  TCategory extends { id: TCategoryId },
  TItem extends { categoryId: TCategoryId },
>({
  isEnabled,
  defaultCategories,
  defaultCategoryId,
  fetchSnapshot,
  fallbackErrorMessage,
  formatUpdatedAtLabel,
}: UseSnapshotBoardOptions<TCategoryId, TCategory, TItem>): SnapshotBoardState<
  TCategoryId,
  TCategory,
  TItem
> {
  type TSnapshot = BoardSnapshotPayload<TCategoryId, TCategory, TItem>;

  const [snapshot, setSnapshot] = useState<TSnapshot | null>(null);
  const [activeCategoryId, setActiveCategoryId] =
    useState<TCategoryId>(defaultCategoryId);
  const [isLoading, setIsLoading] = useState(false);
  const [isRefreshing, setIsRefreshing] = useState(false);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);
  const [nowMs, setNowMs] = useState(() => Date.now());

  const snapshotRef = useRef<TSnapshot | null>(null);
  const lastFetchedAtRef = useRef<number>(0);
  const controllerRef = useRef<AbortController | null>(null);
  const inFlightRef = useRef(false);

  const loadSnapshot = useCallback(async () => {
    if (inFlightRef.current) {
      return;
    }

    controllerRef.current?.abort();
    const controller = new AbortController();
    controllerRef.current = controller;
    inFlightRef.current = true;

    const hasExistingData = snapshotRef.current !== null;
    if (hasExistingData) {
      setIsRefreshing(true);
    } else {
      setIsLoading(true);
    }
    setErrorMessage(null);

    try {
      const nextSnapshot = await fetchSnapshot(controller.signal);
      if (controller.signal.aborted) {
        return;
      }
      snapshotRef.current = nextSnapshot;
      lastFetchedAtRef.current = Date.now();
      setNowMs(lastFetchedAtRef.current);
      setSnapshot(nextSnapshot);
      setErrorMessage(null);
    } catch (error: unknown) {
      if (error instanceof DOMException && error.name === 'AbortError') {
        return;
      }
      setErrorMessage(resolveErrorMessage(error, fallbackErrorMessage));
    } finally {
      if (controllerRef.current === controller) {
        controllerRef.current = null;
        inFlightRef.current = false;
        setIsLoading(false);
        setIsRefreshing(false);
      }
    }
  }, [fetchSnapshot, fallbackErrorMessage]);

  // 板块激活时：首次自动拉取；已有快照时同步相对时间并在超过保鲜窗口后自动刷新；关闭或切离时清理残留错误
  useEffect(() => {
    if (!isEnabled) {
      if (snapshotRef.current !== null) {
        setErrorMessage(null);
      }
      return;
    }

    const currentNow = Date.now();
    setNowMs(currentNow);

    const isStale =
      snapshotRef.current === null ||
      currentNow - lastFetchedAtRef.current >= AUTO_REFRESH_STALE_MS;
    if (isStale) {
      void loadSnapshot();
    }
  }, [isEnabled, loadSnapshot]);

  // 组件卸载时取消未完成请求
  useEffect(() => {
    return () => {
      controllerRef.current?.abort();
      controllerRef.current = null;
      inFlightRef.current = false;
    };
  }, []);

  const categories = snapshot?.categories ?? defaultCategories;

  const activeCategory = useMemo(
    () =>
      categories.find((category) => category.id === activeCategoryId) ??
      categories[0],
    [categories, activeCategoryId],
  );

  const items = useMemo<readonly TItem[]>(() => {
    if (!snapshot) {
      return [];
    }
    return snapshot.items.filter(
      (item) => item.categoryId === activeCategory.id,
    );
  }, [snapshot, activeCategory.id]);

  const updatedAtLabel = useMemo(
    () =>
      formatUpdatedAtLabel({
        snapshot,
        nowMs,
        isLoading,
        errorMessage,
      }),
    [formatUpdatedAtLabel, snapshot, nowMs, isLoading, errorMessage],
  );

  const selectCategory = useCallback((categoryId: TCategoryId) => {
    setActiveCategoryId(categoryId);
  }, []);

  const refresh = useCallback(() => {
    void loadSnapshot();
  }, [loadSnapshot]);

  return {
    categories,
    activeCategoryId: activeCategory.id,
    activeCategory,
    items,
    updatedAtLabel,
    nowMs,
    isLoading,
    isRefreshing,
    errorMessage,
    selectCategory,
    refresh,
  };
}
