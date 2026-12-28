import { useCallback, useEffect, useRef, useState } from 'react';
import {
  fetchWeReadBooks,
  type WeReadCatalogBook,
} from '@/entities/bookshelf';
import { useBookshelfErrorHandler } from './useBookshelfErrorHandler';

const SEARCH_DEBOUNCE_MS = 250;
const FALLBACK_ERROR_MESSAGE = '获取微信读书书架失败，请稍后重试';

export type WeReadBookSearchStatus =
  | 'loading'
  | 'ready'
  | 'unbound'
  | 'key_invalid'
  | 'error';

export interface UseWeReadBookSearchResult {
  status: WeReadBookSearchStatus;
  items: readonly WeReadCatalogBook[];
  isRefreshing: boolean;
  errorMessage: string | null;
  refresh: () => void;
  retry: () => void;
}

export function useWeReadBookSearch(
  isOpen: boolean,
  keyword: string,
): UseWeReadBookSearchResult {
  const handleBookshelfError = useBookshelfErrorHandler();

  const [status, setStatus] = useState<WeReadBookSearchStatus>('loading');
  const [items, setItems] = useState<readonly WeReadCatalogBook[]>([]);
  const [isRefreshing, setIsRefreshing] = useState(false);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);

  const controllerRef = useRef<AbortController | null>(null);
  const debounceTimerRef = useRef<number | null>(null);
  const hasLoadedOnceRef = useRef(false);
  const latestKeywordRef = useRef(keyword);
  latestKeywordRef.current = keyword;

  const clearPendingWork = useCallback(() => {
    if (debounceTimerRef.current !== null) {
      window.clearTimeout(debounceTimerRef.current);
      debounceTimerRef.current = null;
    }
    controllerRef.current?.abort();
    controllerRef.current = null;
  }, []);

  const executeSearch = useCallback(
    async (query: string, forceRefresh: boolean) => {
      clearPendingWork();

      const controller = new AbortController();
      controllerRef.current = controller;

      setStatus('loading');
      setIsRefreshing(forceRefresh);
      setErrorMessage(null);

      try {
        const nextItems = await fetchWeReadBooks({
          keyword: query,
          refresh: forceRefresh,
          signal: controller.signal,
        });
        if (controller.signal.aborted || controllerRef.current !== controller) {
          return;
        }

        hasLoadedOnceRef.current = true;
        setItems(nextItems);
        setStatus('ready');
      } catch (error: unknown) {
        if (
          controller.signal.aborted ||
          controllerRef.current !== controller ||
          (error instanceof DOMException && error.name === 'AbortError')
        ) {
          return;
        }

        const resolved = handleBookshelfError(error, FALLBACK_ERROR_MESSAGE);
        setErrorMessage(resolved.message);
        setStatus(
          resolved.kind === 'unbound' || resolved.kind === 'key_invalid'
            ? resolved.kind
            : 'error',
        );
      } finally {
        if (controllerRef.current === controller) {
          controllerRef.current = null;
          setIsRefreshing(false);
        }
      }
    },
    [clearPendingWork, handleBookshelfError],
  );

  useEffect(() => {
    if (!isOpen) {
      clearPendingWork();
      hasLoadedOnceRef.current = false;
      setItems([]);
      setStatus('loading');
      setIsRefreshing(false);
      setErrorMessage(null);
      return;
    }

    const delayMs = hasLoadedOnceRef.current ? SEARCH_DEBOUNCE_MS : 0;
    if (delayMs === 0) {
      void executeSearch(keyword, false);
    } else {
      if (debounceTimerRef.current !== null) {
        window.clearTimeout(debounceTimerRef.current);
      }
      debounceTimerRef.current = window.setTimeout(() => {
        debounceTimerRef.current = null;
        void executeSearch(keyword, false);
      }, delayMs);
    }

    return () => {
      if (debounceTimerRef.current !== null) {
        window.clearTimeout(debounceTimerRef.current);
        debounceTimerRef.current = null;
      }
    };
  }, [isOpen, keyword, clearPendingWork, executeSearch]);

  useEffect(() => {
    return () => {
      clearPendingWork();
    };
  }, [clearPendingWork]);

  const refresh = useCallback(() => {
    void executeSearch(latestKeywordRef.current, true);
  }, [executeSearch]);

  const retry = useCallback(() => {
    void executeSearch(latestKeywordRef.current, false);
  }, [executeSearch]);

  return {
    status,
    items,
    isRefreshing,
    errorMessage,
    refresh,
    retry,
  };
}
