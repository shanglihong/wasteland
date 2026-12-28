import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import {
  fetchShelfBooks,
  fetchShelfTags,
  syncShelfBooks,
  syncShelfTags,
  type BookStatusFilter,
  type BookshelfStatusCounts,
  type ShelfBook,
  type ShelfTag,
} from '@/entities/bookshelf';
import { useBookshelfErrorHandler } from '@/features/bookshelf-manage';

const KEYWORD_DEBOUNCE_MS = 250;
const FALLBACK_BOOKS_ERROR = '加载书架书籍失败，请稍后重试';

export type BookshelfLoadStatus = 'loading' | 'ready' | 'unbound' | 'error';

export interface UseBookshelfDataParams {
  status: BookStatusFilter;
  selectedTagIds: readonly string[];
  keyword: string;
}

export interface UseBookshelfDataResult {
  booksStatus: BookshelfLoadStatus;
  books: readonly ShelfBook[];
  counts: BookshelfStatusCounts;
  tags: readonly ShelfTag[];
  tagCounts: Readonly<Record<string, number>>;
  errorMessage: string | null;
  applyBookUpdate: (updated: ShelfBook) => void;
  refreshBooks: () => void;
  refreshTags: () => void;
  refreshAll: () => void;
}

const EMPTY_COUNTS: BookshelfStatusCounts = {
  all: 0,
  reading: 0,
  completed: 0,
};

export function useBookshelfData({
  status,
  selectedTagIds,
  keyword,
}: UseBookshelfDataParams): UseBookshelfDataResult {
  const handleBookshelfError = useBookshelfErrorHandler();

  const [booksStatus, setBooksStatus] =
    useState<BookshelfLoadStatus>('loading');
  const [books, setBooks] = useState<readonly ShelfBook[]>([]);
  const [counts, setCounts] = useState<BookshelfStatusCounts>(EMPTY_COUNTS);
  const [tags, setTags] = useState<readonly ShelfTag[]>([]);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);

  const booksControllerRef = useRef<AbortController | null>(null);
  const tagsControllerRef = useRef<AbortController | null>(null);
  const debounceTimerRef = useRef<number | null>(null);
  const prevKeywordRef = useRef(keyword);
  const latestParamsRef = useRef({ status, selectedTagIds, keyword });
  latestParamsRef.current = { status, selectedTagIds, keyword };

  const selectedTagKey = selectedTagIds.join(',');

  const loadTags = useCallback(async () => {
    tagsControllerRef.current?.abort();
    const controller = new AbortController();
    tagsControllerRef.current = controller;

    try {
      const nextTags = await fetchShelfTags(controller.signal);
      if (controller.signal.aborted || tagsControllerRef.current !== controller) {
        return;
      }
      setTags(nextTags);
      syncShelfTags(nextTags);
    } catch (err: unknown) {
      if (
        controller.signal.aborted ||
        tagsControllerRef.current !== controller ||
        (err instanceof DOMException && err.name === 'AbortError')
      ) {
        return;
      }
      handleBookshelfError(err, '加载书架标签失败');
    } finally {
      if (tagsControllerRef.current === controller) {
        tagsControllerRef.current = null;
      }
    }
  }, [handleBookshelfError]);

  const loadBooks = useCallback(
    async (
      nextStatus: BookStatusFilter,
      nextTagIds: readonly string[],
      nextKeyword: string,
    ) => {
      if (debounceTimerRef.current !== null) {
        window.clearTimeout(debounceTimerRef.current);
        debounceTimerRef.current = null;
      }
      booksControllerRef.current?.abort();

      const controller = new AbortController();
      booksControllerRef.current = controller;
      setBooksStatus('loading');
      setErrorMessage(null);

      try {
        const result = await fetchShelfBooks({
          status: nextStatus,
          tagIds: nextTagIds,
          keyword: nextKeyword,
          signal: controller.signal,
        });
        if (
          controller.signal.aborted ||
          booksControllerRef.current !== controller
        ) {
          return;
        }

        setBooks(result.items);
        setCounts(result.counts);
        setBooksStatus('ready');
        syncShelfBooks(result.items);
      } catch (err: unknown) {
        if (
          controller.signal.aborted ||
          booksControllerRef.current !== controller ||
          (err instanceof DOMException && err.name === 'AbortError')
        ) {
          return;
        }

        const resolved = handleBookshelfError(err, FALLBACK_BOOKS_ERROR);
        setErrorMessage(resolved.message);
        setBooksStatus(resolved.kind === 'unbound' ? 'unbound' : 'error');
      } finally {
        if (booksControllerRef.current === controller) {
          booksControllerRef.current = null;
        }
      }
    },
    [handleBookshelfError],
  );

  // 初始加载标签列表
  useEffect(() => {
    void loadTags();
    return () => {
      tagsControllerRef.current?.abort();
      tagsControllerRef.current = null;
    };
  }, [loadTags]);

  // 筛选条件变化时拉取书架列表（关键词防抖，状态与标签切换立即请求）
  useEffect(() => {
    const keywordChanged = prevKeywordRef.current !== keyword;
    prevKeywordRef.current = keyword;

    const tagIdsSnapshot = selectedTagKey
      ? selectedTagKey.split(',')
      : [];

    if (keywordChanged) {
      if (debounceTimerRef.current !== null) {
        window.clearTimeout(debounceTimerRef.current);
      }
      debounceTimerRef.current = window.setTimeout(() => {
        debounceTimerRef.current = null;
        void loadBooks(status, tagIdsSnapshot, keyword);
      }, KEYWORD_DEBOUNCE_MS);
    } else {
      void loadBooks(status, tagIdsSnapshot, keyword);
    }

    return () => {
      if (debounceTimerRef.current !== null) {
        window.clearTimeout(debounceTimerRef.current);
        debounceTimerRef.current = null;
      }
    };
  }, [status, selectedTagKey, keyword, loadBooks]);

  useEffect(() => {
    return () => {
      booksControllerRef.current?.abort();
      booksControllerRef.current = null;
    };
  }, []);

  const tagCounts = useMemo<Record<string, number>>(() => {
    const map: Record<string, number> = {};
    for (const tag of tags) {
      map[tag.id] = tag.bookCount ?? 0;
    }
    return map;
  }, [tags]);

  const applyBookUpdate = useCallback(
    (updated: ShelfBook) => {
      if (latestParamsRef.current.selectedTagIds.length > 0) {
        void loadTags();
        const {
          status: currentStatus,
          selectedTagIds: currentTags,
          keyword: currentKeyword,
        } = latestParamsRef.current;
        void loadBooks(currentStatus, currentTags, currentKeyword);
        return;
      }
      setBooks((prev) =>
        prev.map((item) => (item.id === updated.id ? updated : item)),
      );
      void loadTags();
    },
    [loadBooks, loadTags],
  );

  const refreshBooks = useCallback(() => {
    const {
      status: currentStatus,
      selectedTagIds: currentTags,
      keyword: currentKeyword,
    } = latestParamsRef.current;
    void loadBooks(currentStatus, currentTags, currentKeyword);
  }, [loadBooks]);

  const refreshTags = useCallback(() => {
    void loadTags();
  }, [loadTags]);

  const refreshAll = useCallback(() => {
    void loadTags();
    const {
      status: currentStatus,
      selectedTagIds: currentTags,
      keyword: currentKeyword,
    } = latestParamsRef.current;
    void loadBooks(currentStatus, currentTags, currentKeyword);
  }, [loadBooks, loadTags]);

  return {
    booksStatus,
    books,
    counts,
    tags,
    tagCounts,
    errorMessage,
    applyBookUpdate,
    refreshBooks,
    refreshTags,
    refreshAll,
  };
}
