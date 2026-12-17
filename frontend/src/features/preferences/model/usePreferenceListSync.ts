import { useCallback, useEffect, useRef, useState } from 'react';
import { useDispatch, useSelector } from 'react-redux';
import { isApiError } from '@/shared/api';
import { clearCurrentUser, selectCurrentUser } from '@/entities/user';

export interface PreferenceNotice {
  tone: 'success' | 'info' | 'error';
  message: string;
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

const NOTICE_DURATION_MS = 3200;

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
  const [notice, setNotice] = useState<PreferenceNotice | null>(null);

  const isMountedRef = useRef(true);
  const rawItemsRef = useRef(rawItems);
  rawItemsRef.current = rawItems;

  const isFlushingRef = useRef(false);
  const flushPromiseRef = useRef<Promise<boolean> | null>(null);
  const pendingOpRef = useRef<PendingOp<T> | null>(null);
  const rollbackItemsRef = useRef<T[] | undefined>(undefined);
  const hasRollbackRef = useRef(false);

  useEffect(() => {
    isMountedRef.current = true;
    return () => {
      isMountedRef.current = false;
    };
  }, []);

  useEffect(() => {
    if (!notice) {
      return;
    }
    const timerId = window.setTimeout(() => {
      setNotice(null);
    }, NOTICE_DURATION_MS);
    return () => {
      window.clearTimeout(timerId);
    };
  }, [notice]);

  const showNotice = useCallback((nextNotice: PreferenceNotice | null) => {
    if (isMountedRef.current) {
      setNotice(nextNotice);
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
        while (pendingOpRef.current !== null) {
          const op = pendingOpRef.current;
          pendingOpRef.current = null;

          try {
            if (op.type === 'save') {
              const saved = await persistRemote(op.items);
              if (pendingOpRef.current === null) {
                commitLocal(saved);
                hasRollbackRef.current = false;
                if (op.successMessage) {
                  showNotice({ tone: 'success', message: op.successMessage });
                }
              }
            } else {
              await resetRemote();
              if (pendingOpRef.current === null) {
                commitLocal(undefined);
                hasRollbackRef.current = false;
                showNotice({ tone: 'info', message: op.successMessage });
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
            showNotice({ tone: 'error', message: resolved.message });
            break;
          }
        }
      } finally {
        isFlushingRef.current = false;
        flushPromiseRef.current = null;
        if (isMountedRef.current) {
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
    showNotice,
  ]);

  const enqueueOp = useCallback(
    (op: PendingOp<T>): Promise<boolean> => {
      if (!hasRollbackRef.current) {
        rollbackItemsRef.current = rawItemsRef.current;
        hasRollbackRef.current = true;
      }

      commitLocal(op.type === 'save' ? op.items : undefined);
      pendingOpRef.current = op;
      return flushPendingOps();
    },
    [commitLocal, flushPendingOps],
  );

  const saveList = useCallback(
    (nextItems: T[], successMessage?: string): boolean => {
      if (!currentUser) {
        showNotice({ tone: 'error', message: '请先登录后再保存配置' });
        return false;
      }

      void enqueueOp({
        type: 'save',
        items: nextItems,
        successMessage,
      });
      return true;
    },
    [currentUser, enqueueOp, showNotice],
  );

  const resetList = useCallback(
    async (successMessage: string): Promise<boolean> => {
      if (!currentUser) {
        showNotice({ tone: 'error', message: '请先登录后再操作' });
        return false;
      }

      return enqueueOp({
        type: 'reset',
        successMessage,
      });
    },
    [currentUser, enqueueOp, showNotice],
  );

  return {
    isSyncing,
    notice,
    showNotice,
    saveList,
    resetList,
  };
}
