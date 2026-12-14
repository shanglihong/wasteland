import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { isApiError } from '@/shared/api';
import {
  DEFAULT_HOT_TOPIC_CATEGORY_ID,
  HOT_TOPIC_CATEGORIES,
  fetchHotTopics,
  formatSnapshotUpdatedAt,
  type HotTopicCategoryConfig,
  type HotTopicCategoryId,
  type HotTopicItem,
  type HotTopicSnapshot,
} from '@/entities/hot-topics';

const AUTO_REFRESH_STALE_MS = 2 * 60 * 1000;

export interface HotTopicsBoardState {
  categories: readonly HotTopicCategoryConfig[];
  activeCategoryId: HotTopicCategoryId;
  activeCategory: HotTopicCategoryConfig;
  items: readonly HotTopicItem[];
  updatedAtLabel: string;
  nowMs: number;
  isLoading: boolean;
  isRefreshing: boolean;
  errorMessage: string | null;
  selectCategory: (categoryId: HotTopicCategoryId) => void;
  refresh: () => void;
}

function resolveErrorMessage(error: unknown): string {
  if (isApiError(error) && error.message) {
    return error.message;
  }
  return '加载热点榜单失败，请稍后重试';
}

export function useHotTopicsBoard(isEnabled: boolean): HotTopicsBoardState {
  const [snapshot, setSnapshot] = useState<HotTopicSnapshot | null>(null);
  const [activeCategoryId, setActiveCategoryId] = useState<HotTopicCategoryId>(
    DEFAULT_HOT_TOPIC_CATEGORY_ID,
  );
  const [isLoading, setIsLoading] = useState(false);
  const [isRefreshing, setIsRefreshing] = useState(false);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);
  const [nowMs, setNowMs] = useState(() => Date.now());

  const snapshotRef = useRef<HotTopicSnapshot | null>(null);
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
      const nextSnapshot = await fetchHotTopics(controller.signal);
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
      setErrorMessage(resolveErrorMessage(error));
    } finally {
      if (controllerRef.current === controller) {
        controllerRef.current = null;
        inFlightRef.current = false;
        setIsLoading(false);
        setIsRefreshing(false);
      }
    }
  }, []);

  // 抽屉打开时：首次自动拉取；已有快照时同步相对时间并在超过保鲜窗口后自动刷新；关闭时清理残留的刷新错误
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

  const categories = snapshot?.categories ?? HOT_TOPIC_CATEGORIES;

  const activeCategory = useMemo(
    () =>
      categories.find((category) => category.id === activeCategoryId) ??
      categories[0],
    [categories, activeCategoryId],
  );

  const items = useMemo<readonly HotTopicItem[]>(() => {
    if (!snapshot) {
      return [];
    }
    return snapshot.items.filter(
      (item) => item.categoryId === activeCategory.id,
    );
  }, [snapshot, activeCategory.id]);

  const updatedAtLabel = useMemo(() => {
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
  }, [snapshot, nowMs, isLoading, errorMessage]);

  const selectCategory = useCallback((categoryId: HotTopicCategoryId) => {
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
