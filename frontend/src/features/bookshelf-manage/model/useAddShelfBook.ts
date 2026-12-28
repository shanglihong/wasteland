import { useCallback, useEffect, useRef, useState } from 'react';
import {
  MAX_READING_GOAL_LENGTH,
  createShelfBook,
  upsertShelfBook,
  type ShelfBook,
} from '@/entities/bookshelf';
import { useBookshelfErrorHandler } from './useBookshelfErrorHandler';

const FALLBACK_SUBMIT_ERROR = '加入书架失败，请稍后重试';

export interface AddShelfBookError {
  message: string;
  needsWeReadSettings: boolean;
}

export interface UseAddShelfBookResult {
  isSubmitting: boolean;
  error: AddShelfBookError | null;
  submit: (sourceBookId: string, readingGoal: string) => Promise<ShelfBook | null>;
  clearError: () => void;
  reset: () => void;
}

export function useAddShelfBook(): UseAddShelfBookResult {
  const handleBookshelfError = useBookshelfErrorHandler();
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [error, setError] = useState<AddShelfBookError | null>(null);
  const controllerRef = useRef<AbortController | null>(null);

  const clearError = useCallback(() => {
    setError(null);
  }, []);

  const reset = useCallback(() => {
    controllerRef.current?.abort();
    controllerRef.current = null;
    setIsSubmitting(false);
    setError(null);
  }, []);

  useEffect(() => {
    return () => {
      controllerRef.current?.abort();
      controllerRef.current = null;
    };
  }, []);

  const submit = useCallback(
    async (
      sourceBookId: string,
      readingGoal: string,
    ): Promise<ShelfBook | null> => {
      if (controllerRef.current !== null) {
        return null;
      }

      const trimmedGoal = readingGoal.trim();
      if (!trimmedGoal) {
        setError({
          message: '请填写阅读目标后再加入书架',
          needsWeReadSettings: false,
        });
        return null;
      }
      if (trimmedGoal.length > MAX_READING_GOAL_LENGTH) {
        setError({
          message: `阅读目标不能超过 ${MAX_READING_GOAL_LENGTH} 个字`,
          needsWeReadSettings: false,
        });
        return null;
      }

      const controller = new AbortController();
      controllerRef.current = controller;
      setIsSubmitting(true);
      setError(null);

      try {
        const created = await createShelfBook({
          sourceBookId,
          readingGoal: trimmedGoal,
          signal: controller.signal,
        });
        if (controller.signal.aborted || controllerRef.current !== controller) {
          return null;
        }
        upsertShelfBook(created);
        return created;
      } catch (err: unknown) {
        if (
          controller.signal.aborted ||
          controllerRef.current !== controller ||
          (err instanceof DOMException && err.name === 'AbortError')
        ) {
          return null;
        }

        const resolved = handleBookshelfError(err, FALLBACK_SUBMIT_ERROR);
        setError({
          message: resolved.message,
          needsWeReadSettings:
            resolved.kind === 'unbound' || resolved.kind === 'key_invalid',
        });
        return null;
      } finally {
        if (controllerRef.current === controller) {
          controllerRef.current = null;
          setIsSubmitting(false);
        }
      }
    },
    [handleBookshelfError],
  );

  return {
    isSubmitting,
    error,
    submit,
    clearError,
    reset,
  };
}
