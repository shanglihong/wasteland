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
    }
  | {
      type: 'reset';
      successMessage: string;
    };

interface UsePreferenceListSyncOptions<T> {
  rawItems: T[] | undefined;
  commitLocal: (next: T[] | undefined) => void;
  persistRemote: (items: readonly T[]) => Promise<T[]>;
  resetRemote: () => Promise<void>;
  saveErrorFallback: string;
  resetErrorFallback: string;
}

function areListsEqual<T>(a: readonly T[], b: readonly T[]): boolean {
  if (a.length !== b.length) {
    return false;
  }
  return JSON.stringify(a) === JSON.stringify(b);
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
  saveErrorFallback,
  resetErrorFallback,
}: UsePreferenceListSyncOptions<T>) {
  const dispatch = useDispatch();
  const currentUser = useSelector(selectCurrentUser);

  const [isSyncing, setIsSyncing] = useState(false);

  const isMountedRef = useRef(true);
  const rawItemsRef = useRef(rawItems);
  rawItemsRef.current = rawItems;

  const isFlushingRef = useRef(false);
  const flushPromiseRef = useRef<Promise<boolean> | null>(null);
  const debounceTimerRef = useRef<number | null>(null);
  const pendingOpRef = useRef<PendingOp<T> | null>(null);
  const rollbackItemsRef = useRef<T[] | undefined>(undefined);
  const hasRollbackRef = useRef(false);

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
          const op = pendingOpRef.current;
          pendingOpRef.current = null;

          // 防抖窗口内若最终列表与服务端原快照完全一致，直接跳过无效网络请求
          if (
            op.type === 'save' &&
            hasRollbackRef.current &&
            rollbackItemsRef.current !== undefined &&
            areListsEqual(op.items, rollbackItemsRef.current)
          ) {
            if (pendingOpRef.current === null) {
              hasRollbackRef.current = false;
            }
            continue;
          }

          try {
            if (op.type === 'save') {
              const saved = await persistRemote(op.items);
              rollbackItemsRef.current = saved;
              if (pendingOpRef.current === null) {
                commitLocal(saved);
                hasRollbackRef.current = false;
                if (op.successMessage) {
                  toast.success(op.successMessage);
                }
              }
            } else {
              await resetRemote();
              rollbackItemsRef.current = undefined;
              if (pendingOpRef.current === null) {
                commitLocal(undefined);
                hasRollbackRef.current = false;
                toast.info(op.successMessage);
              }
            }
          } catch (error: unknown) {
            lastSucceeded = false;
            pendingOpRef.current = null;
            const fallback =
              op.type === 'save' ? saveErrorFallback : resetErrorFallback;
            const resolved = resolvePreferenceError(error, fallback);
            if (resolved.unauthorized) {
              dispatch(clearCurrentUser());
            } else if (hasRollbackRef.current) {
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
    commitLocal,
    dispatch,
    persistRemote,
    resetErrorFallback,
    resetRemote,
    saveErrorFallback,
  ]);

  const flushPendingOpsRef = useRef(flushPendingOps);
  flushPendingOpsRef.current = flushPendingOps;

  // 页面或 Tab 卸载前立刻 flush 未发出的防抖变更，失败时仍由全局 Toast 提示
  useEffect(() => {
    isMountedRef.current = true;
    return () => {
      isMountedRef.current = false;
      if (debounceTimerRef.current !== null) {
        window.clearTimeout(debounceTimerRef.current);
        debounceTimerRef.current = null;
        if (pendingOpRef.current !== null) {
          void flushPendingOpsRef.current();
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

      commitLocal(nextItems);
      pendingOpRef.current = {
        type: 'save',
        items: nextItems,
        successMessage,
      };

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

      commitLocal(undefined);
      pendingOpRef.current = {
        type: 'reset',
        successMessage,
      };

      return flushPendingOps();
    },
    [clearDebounceTimer, commitLocal, currentUser, flushPendingOps],
  );

  return {
    isSyncing,
    saveList,
    resetList,
  };
}
