import { useCallback, useEffect, useRef, useState } from 'react';
import { useDispatch, useSelector } from 'react-redux';
import { isApiError } from '@/shared/api';
import { toast } from '@/shared/ui';
import { clearCurrentUser, selectCurrentUser } from '@/entities/user';

export interface SaveListOptions {
  debounceMs?: number;
}

type PendingOp<T> =
  | {
      type: 'save';
      items: T[];
      successMessage?: string;
      onSettled?: (ok: boolean) => void;
    }
  | {
      type: 'reset';
      successMessage: string;
      onSettled?: (ok: boolean) => void;
    };

interface UsePreferenceListSyncOptions<T> {
  rawItems: T[] | undefined;
  commitLocal: (next: T[] | undefined) => void;
  persistRemote: (items: readonly T[]) => Promise<T[]>;
  resetRemote: () => Promise<void>;
  isItemEqual: (a: T, b: T) => boolean;
  onSaveSuccess?: (saved: T[], previous: T[] | undefined) => void;
  saveErrorFallback: string;
  resetErrorFallback: string;
}

function areListsEqual<T>(
  a: readonly T[],
  b: readonly T[],
  isItemEqual: (left: T, right: T) => boolean,
): boolean {
  if (a.length !== b.length) {
    return false;
  }
  for (let index = 0; index < a.length; index += 1) {
    if (!isItemEqual(a[index], b[index])) {
      return false;
    }
  }
  return true;
}

function resolvePreferenceError(
  error: unknown,
  fallbackMessage: string,
): { unauthorized: boolean; message: string } {
  if (isApiError(error)) {
    if (error.isUnauthorized()) {
      return {
        unauthorized: true,
        message: '登录状态已失效，请重新登录',
      };
    }
    return {
      unauthorized: false,
      message: error.message,
    };
  }
  return {
    unauthorized: false,
    message: fallbackMessage,
  };
}

export function usePreferenceListSync<T>({
  rawItems,
  commitLocal,
  persistRemote,
  resetRemote,
  isItemEqual,
  onSaveSuccess,
  saveErrorFallback,
  resetErrorFallback,
}: UsePreferenceListSyncOptions<T>) {
  const dispatch = useDispatch();
  const currentUser = useSelector(selectCurrentUser);

  const [isSyncing, setIsSyncing] = useState(false);

  const isMountedRef = useRef(true);
  const currentUserRef = useRef(currentUser);
  currentUserRef.current = currentUser;
  const rawItemsRef = useRef(rawItems);
  rawItemsRef.current = rawItems;

  const isFlushingRef = useRef(false);
  const flushPromiseRef = useRef<Promise<boolean> | null>(null);
  const debounceTimerRef = useRef<number | null>(null);
  const pendingOpRef = useRef<PendingOp<T> | null>(null);
  const rollbackItemsRef = useRef<T[] | undefined>(undefined);
  const hasRollbackRef = useRef(false);

  const takePendingOp = useCallback((): PendingOp<T> | null => {
    const next = pendingOpRef.current;
    pendingOpRef.current = null;
    return next;
  }, []);

  const clearDebounceTimer = useCallback(() => {
    if (debounceTimerRef.current !== null) {
      window.clearTimeout(debounceTimerRef.current);
      debounceTimerRef.current = null;
    }
  }, []);

  const flushPendingOps = useCallback((): Promise<boolean> => {
    if (isFlushingRef.current && flushPromiseRef.current) {
      return flushPromiseRef.current;
    }

    const promise = (async (): Promise<boolean> => {
      isFlushingRef.current = true;
      if (isMountedRef.current) {
        setIsSyncing(true);
      }

      let lastSucceeded = true;

      try {
        while (
          pendingOpRef.current !== null &&
          debounceTimerRef.current === null
        ) {
          if (currentUserRef.current === null) {
            const droppedOp = pendingOpRef.current;
            pendingOpRef.current = null;
            hasRollbackRef.current = false;
            droppedOp.onSettled?.(false);
            lastSucceeded = false;
            break;
          }

          const op = pendingOpRef.current;
          pendingOpRef.current = null;

          // 防抖窗口内若最终列表与服务端原快照完全一致，直接跳过无效网络请求
          if (
            op.type === 'save' &&
            hasRollbackRef.current &&
            rollbackItemsRef.current !== undefined &&
            areListsEqual(op.items, rollbackItemsRef.current, isItemEqual)
          ) {
            if (pendingOpRef.current === null) {
              hasRollbackRef.current = false;
            }
            lastSucceeded = true;
            op.onSettled?.(true);
            continue;
          }

          try {
            if (op.type === 'save') {
              const previousSnapshot = rollbackItemsRef.current;
              const saved = await persistRemote(op.items);
              rollbackItemsRef.current = saved;
              lastSucceeded = true;
              onSaveSuccess?.(saved, previousSnapshot);
              if (pendingOpRef.current === null) {
                commitLocal(saved);
                hasRollbackRef.current = false;
                if (op.successMessage) {
                  toast.success(op.successMessage);
                }
              }
              op.onSettled?.(true);
            } else {
              await resetRemote();
              rollbackItemsRef.current = undefined;
              lastSucceeded = true;
              if (pendingOpRef.current === null) {
                commitLocal(undefined);
                hasRollbackRef.current = false;
                toast.info(op.successMessage);
              }
              op.onSettled?.(true);
            }
          } catch (error: unknown) {
            lastSucceeded = false;
            op.onSettled?.(false);
            const fallback =
              op.type === 'save' ? saveErrorFallback : resetErrorFallback;
            const resolved = resolvePreferenceError(error, fallback);
            if (resolved.unauthorized) {
              clearDebounceTimer();
              const queuedOp = takePendingOp();
              hasRollbackRef.current = false;
              queuedOp?.onSettled?.(false);
              dispatch(clearCurrentUser());
              toast.error(resolved.message);
              break;
            }

            // 在途期间若用户发起了更新的操作，不提前回滚也不清空队列，继续执行最新操作
            if (pendingOpRef.current !== null) {
              continue;
            }

            if (hasRollbackRef.current) {
              commitLocal(rollbackItemsRef.current);
            }
            hasRollbackRef.current = false;
            toast.error(resolved.message);
            break;
          }
        }
      } finally {
        isFlushingRef.current = false;
        flushPromiseRef.current = null;
        if (isMountedRef.current && debounceTimerRef.current === null) {
          setIsSyncing(false);
        }
      }

      return lastSucceeded;
    })();

    flushPromiseRef.current = promise;
    return promise;
  }, [
    clearDebounceTimer,
    commitLocal,
    dispatch,
    isItemEqual,
    onSaveSuccess,
    persistRemote,
    resetErrorFallback,
    resetRemote,
    saveErrorFallback,
    takePendingOp,
  ]);

  const flushPendingOpsRef = useRef(flushPendingOps);
  flushPendingOpsRef.current = flushPendingOps;

  // 页面或 Tab 卸载前仅在仍处于已登录态时 flush 未发出的防抖变更，登出/401 卸载则丢弃未发变更
  useEffect(() => {
    isMountedRef.current = true;
    return () => {
      isMountedRef.current = false;
      if (debounceTimerRef.current !== null) {
        window.clearTimeout(debounceTimerRef.current);
        debounceTimerRef.current = null;
        if (currentUserRef.current !== null && pendingOpRef.current !== null) {
          void flushPendingOpsRef.current();
        } else {
          const droppedOp = pendingOpRef.current;
          pendingOpRef.current = null;
          hasRollbackRef.current = false;
          droppedOp?.onSettled?.(false);
        }
      }
    };
  }, []);

  const saveList = useCallback(
    (
      nextItems: T[],
      successMessage?: string,
      options?: SaveListOptions,
    ): boolean => {
      if (!currentUser) {
        toast.error('请先登录后再保存配置');
        return false;
      }

      if (!hasRollbackRef.current) {
        rollbackItemsRef.current = rawItemsRef.current;
        hasRollbackRef.current = true;
      }

      const previousPending = pendingOpRef.current;
      commitLocal(nextItems);
      pendingOpRef.current = {
        type: 'save',
        items: nextItems,
        successMessage,
      };
      previousPending?.onSettled?.(false);

      clearDebounceTimer();
      const debounceMs = options?.debounceMs ?? 0;

      if (debounceMs > 0) {
        if (isMountedRef.current) {
          setIsSyncing(true);
        }
        debounceTimerRef.current = window.setTimeout(() => {
          debounceTimerRef.current = null;
          void flushPendingOpsRef.current();
        }, debounceMs);
      } else {
        void flushPendingOps();
      }

      return true;
    },
    [clearDebounceTimer, commitLocal, currentUser, flushPendingOps],
  );

  const resetList = useCallback(
    async (successMessage: string): Promise<boolean> => {
      if (!currentUser) {
        toast.error('请先登录后再操作');
        return false;
      }

      clearDebounceTimer();
      if (!hasRollbackRef.current) {
        rollbackItemsRef.current = rawItemsRef.current;
        hasRollbackRef.current = true;
      }

      const previousPending = pendingOpRef.current;
      commitLocal(undefined);

      const resetOutcome = new Promise<boolean>((resolve) => {
        pendingOpRef.current = {
          type: 'reset',
          successMessage,
          onSettled: resolve,
        };
      });
      previousPending?.onSettled?.(false);

      void flushPendingOps();
      return resetOutcome;
    },
    [clearDebounceTimer, commitLocal, currentUser, flushPendingOps],
  );

  return {
    isSyncing,
    saveList,
    resetList,
  };
}
