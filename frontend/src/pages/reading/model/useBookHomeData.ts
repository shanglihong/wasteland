import { useCallback, useEffect, useRef, useState } from 'react';
import { isApiError } from '@/shared/api';
import {
  BOOKSHELF_ERROR_CODES,
  fetchBookFoldersApi,
  fetchShelfBookDetail,
  removeBookFromShelf,
  syncBookFolders,
  upsertShelfBook,
  useBookshelf,
  type ShelfBook,
} from '@/entities/bookshelf';
import { useBookshelfErrorHandler } from '@/features/bookshelf-manage';

export type BookHomeLoadStatus =
  | 'loading'
  | 'ready'
  | 'not_found'
  | 'unbound'
  | 'error';

export interface UseBookHomeDataResult {
  status: BookHomeLoadStatus;
  book: ShelfBook | null;
  errorMessage: string | null;
  refreshBook: () => void;
}

const FALLBACK_LOAD_ERROR = '加载书籍主页失败，请稍后重试';

interface LoadState {
  bookId: string;
  status: BookHomeLoadStatus;
  errorMessage: string | null;
}

export function useBookHomeData(
  bookId: string | undefined,
): UseBookHomeDataResult {
  const handleBookshelfError = useBookshelfErrorHandler();
  const { books } = useBookshelf();
  const normalizedBookId = bookId?.trim() ?? '';
  const cachedBook = normalizedBookId
    ? (books.find((item) => item.id === normalizedBookId) ?? null)
    : null;

  const [loadState, setLoadState] = useState<LoadState>(() => ({
    bookId: normalizedBookId,
    status: !normalizedBookId ? 'not_found' : cachedBook ? 'ready' : 'loading',
    errorMessage: null,
  }));

  const controllerRef = useRef<AbortController | null>(null);
  const hasCachedBookRef = useRef(Boolean(cachedBook));
  hasCachedBookRef.current = Boolean(cachedBook);

  const loadBook = useCallback(
    async (targetBookId: string, showLoading: boolean) => {
      controllerRef.current?.abort();
      const controller = new AbortController();
      controllerRef.current = controller;

      if (showLoading) {
        setLoadState({
          bookId: targetBookId,
          status: 'loading',
          errorMessage: null,
        });
      }

      try {
        const [detail, folders] = await Promise.all([
          fetchShelfBookDetail(targetBookId, controller.signal),
          fetchBookFoldersApi(targetBookId, controller.signal),
        ]);
        if (controller.signal.aborted || controllerRef.current !== controller) {
          return;
        }
        upsertShelfBook(detail, { replaceConcepts: true });
        syncBookFolders(detail.id, folders);
        setLoadState({
          bookId: targetBookId,
          status: 'ready',
          errorMessage: null,
        });
      } catch (err: unknown) {
        if (
          controller.signal.aborted ||
          controllerRef.current !== controller ||
          (err instanceof DOMException && err.name === 'AbortError')
        ) {
          return;
        }

        if (
          isApiError(err) &&
          (err.code === BOOKSHELF_ERROR_CODES.BOOK_NOT_FOUND ||
            err.status === 404)
        ) {
          removeBookFromShelf(targetBookId);
          setLoadState({
            bookId: targetBookId,
            status: 'not_found',
            errorMessage: err.message || '未找到该书籍',
          });
          return;
        }

        const resolved = handleBookshelfError(err, FALLBACK_LOAD_ERROR);
        if (resolved.kind === 'unauthorized') {
          return;
        }
        if (resolved.kind === 'unbound') {
          setLoadState({
            bookId: targetBookId,
            status: 'unbound',
            errorMessage: resolved.message,
          });
          return;
        }
        setLoadState({
          bookId: targetBookId,
          status: 'error',
          errorMessage: resolved.message,
        });
      } finally {
        if (controllerRef.current === controller) {
          controllerRef.current = null;
        }
      }
    },
    [handleBookshelfError],
  );

  useEffect(() => {
    if (!normalizedBookId) {
      controllerRef.current?.abort();
      setLoadState({
        bookId: '',
        status: 'not_found',
        errorMessage: null,
      });
      return;
    }

    void loadBook(normalizedBookId, !hasCachedBookRef.current);

    return () => {
      controllerRef.current?.abort();
    };
  }, [normalizedBookId, loadBook]);

  const refreshBook = useCallback(() => {
    if (!normalizedBookId) {
      return;
    }
    void loadBook(normalizedBookId, true);
  }, [normalizedBookId, loadBook]);

  const effectiveStatus: BookHomeLoadStatus = !normalizedBookId
    ? 'not_found'
    : loadState.bookId === normalizedBookId
      ? loadState.status
      : cachedBook
        ? 'ready'
        : 'loading';

  const effectiveError =
    loadState.bookId === normalizedBookId ? loadState.errorMessage : null;

  return {
    status: effectiveStatus,
    book: effectiveStatus === 'ready' ? cachedBook : null,
    errorMessage: effectiveError,
    refreshBook,
  };
}
