import { useCallback, useEffect, useId, useMemo, useRef, useState } from 'react';
import { useDispatch, useSelector } from 'react-redux';
import { isApiError } from '@/shared/api';
import { formatSnapshotUpdatedAt } from '@/shared/lib';
import {
  READING_PROGRESS_ERROR_CODES,
  fetchReadingProgress,
  getLocalCalendarDaysSince,
  getStagnationInfo,
  type ReadingProgressItem,
  type ReadingProgressSnapshot,
  type StagnationInfo,
} from '@/entities/reading-progress';
import {
  clearCurrentUser,
  selectCurrentUser,
  setCurrentUserWeReadBinding,
} from '@/entities/user';

const AUTO_REFRESH_STALE_MS = 2 * 60 * 1000;
const FALLBACK_KEY_INVALID_MESSAGE = '微信读书密钥已失效，请前往设置重新绑定';
const FALLBACK_UNAVAILABLE_MESSAGE = '阅读进度正在同步中，请稍后查看';
const FALLBACK_ERROR_MESSAGE = '加载阅读进度失败，请稍后重试';

export type ReadingProgressStatus =
  | 'loading'
  | 'ready'
  | 'unavailable'
  | 'key_invalid'
  | 'error';

export interface ReadingProgressEntry {
  item: ReadingProgressItem;
  stagnation: StagnationInfo;
}

export interface ReadingProgressWidgetState {
  status: ReadingProgressStatus;
  entries: readonly ReadingProgressEntry[];
  primaryProgress: number;
  stagnantCount: number;
  isKeyInvalid: boolean;
  isLoading: boolean;
  errorMessage: string | null;
  updatedAtLabel: string;
  isOpen: boolean;
  panelId: string;
  containerRef: React.RefObject<HTMLDivElement>;
  triggerRef: React.RefObject<HTMLButtonElement>;
  toggle: () => void;
  close: (restoreFocus?: boolean) => void;
  retry: () => void;
}

type ResolvedProgressError =
  | { kind: 'unauthorized' }
  | { kind: 'unbound' }
  | { kind: 'key_invalid'; message: string }
  | { kind: 'unavailable'; message: string }
  | { kind: 'error'; message: string };

function resolveProgressError(error: unknown): ResolvedProgressError {
  if (!isApiError(error)) {
    return { kind: 'error', message: FALLBACK_ERROR_MESSAGE };
  }

  if (error.isUnauthorized()) {
    return { kind: 'unauthorized' };
  }
  if (error.code === READING_PROGRESS_ERROR_CODES.WEREAD_UNBOUND) {
    return { kind: 'unbound' };
  }
  if (error.code === READING_PROGRESS_ERROR_CODES.WEREAD_KEY_INVALID) {
    return {
      kind: 'key_invalid',
      message: error.message || FALLBACK_KEY_INVALID_MESSAGE,
    };
  }
  if (error.code === READING_PROGRESS_ERROR_CODES.PROGRESS_UNAVAILABLE) {
    return {
      kind: 'unavailable',
      message: error.message || FALLBACK_UNAVAILABLE_MESSAGE,
    };
  }
  return {
    kind: 'error',
    message: error.message || FALLBACK_ERROR_MESSAGE,
  };
}

function formatProgressUpdatedAtLabel(
  status: ReadingProgressStatus,
  snapshot: ReadingProgressSnapshot | null,
  nowMs: number,
): string {
  if (status === 'ready' && snapshot) {
    return formatSnapshotUpdatedAt(snapshot.updatedAt, nowMs);
  }
  if (status === 'key_invalid') {
    return '密钥已失效';
  }
  if (status === 'unavailable') {
    return '等待首次同步';
  }
  if (status === 'loading') {
    return '正在同步进度';
  }
  return '暂未获取到进度';
}

export function useReadingProgress(): ReadingProgressWidgetState {
  const dispatch = useDispatch();
  const currentUser = useSelector(selectCurrentUser);
  const userId = currentUser?.id ?? null;
  const isWeReadBound = Boolean(currentUser?.weread.bound);
  const weReadUpdatedAt = currentUser?.weread.updatedAt ?? '';

  const [isOpen, setIsOpen] = useState(false);
  const [status, setStatus] = useState<ReadingProgressStatus>('loading');
  const [snapshot, setSnapshot] = useState<ReadingProgressSnapshot | null>(
    null,
  );
  const [errorMessage, setErrorMessage] = useState<string | null>(null);
  const [isLoading, setIsLoading] = useState(false);
  const [nowMs, setNowMs] = useState(() => Date.now());

  const panelId = useId();
  const containerRef = useRef<HTMLDivElement>(null);
  const triggerRef = useRef<HTMLButtonElement>(null);

  const snapshotRef = useRef<ReadingProgressSnapshot | null>(null);
  const statusRef = useRef<ReadingProgressStatus>('loading');
  const lastFetchedAtRef = useRef<number>(0);
  const controllerRef = useRef<AbortController | null>(null);

  const updateStatus = useCallback((nextStatus: ReadingProgressStatus) => {
    statusRef.current = nextStatus;
    setStatus(nextStatus);
  }, []);

  const loadProgress = useCallback(async () => {
    if (controllerRef.current !== null) {
      return;
    }

    const controller = new AbortController();
    controllerRef.current = controller;

    const hasExistingSnapshot = snapshotRef.current !== null;
    setIsLoading(true);
    if (!hasExistingSnapshot) {
      updateStatus('loading');
      setErrorMessage(null);
    }

    try {
      const nextSnapshot = await fetchReadingProgress(controller.signal);
      if (controller.signal.aborted || controllerRef.current !== controller) {
        return;
      }

      const fetchedAt = Date.now();
      snapshotRef.current = nextSnapshot;
      lastFetchedAtRef.current = fetchedAt;
      setNowMs(fetchedAt);
      setSnapshot(nextSnapshot);
      setErrorMessage(null);
      updateStatus('ready');
    } catch (error: unknown) {
      if (
        controller.signal.aborted ||
        controllerRef.current !== controller ||
        (error instanceof DOMException && error.name === 'AbortError')
      ) {
        return;
      }

      const resolved = resolveProgressError(error);
      if (resolved.kind === 'unauthorized') {
        dispatch(clearCurrentUser());
        return;
      }
      if (resolved.kind === 'unbound') {
        dispatch(setCurrentUserWeReadBinding({ bound: false }));
        return;
      }
      if (resolved.kind === 'key_invalid') {
        snapshotRef.current = null;
        lastFetchedAtRef.current = 0;
        setSnapshot(null);
        setErrorMessage(resolved.message);
        updateStatus('key_invalid');
        return;
      }

      // 已有快照时后台静默刷新遇到临时故障保留旧快照，避免界面闪回错误态
      if (snapshotRef.current === null) {
        setErrorMessage(resolved.message);
        updateStatus(resolved.kind);
      }
    } finally {
      if (controllerRef.current === controller) {
        controllerRef.current = null;
        setIsLoading(false);
      }
    }
  }, [dispatch, updateStatus]);

  // 挂载或用户/微信读书密钥版本变化时静默拉取一次，保证首屏微型进度环与提醒态立即可见
  useEffect(() => {
    if (!userId || !isWeReadBound) {
      return;
    }

    snapshotRef.current = null;
    lastFetchedAtRef.current = 0;
    setSnapshot(null);
    setErrorMessage(null);
    updateStatus('loading');

    void loadProgress();

    return () => {
      controllerRef.current?.abort();
      controllerRef.current = null;
    };
  }, [userId, isWeReadBound, weReadUpdatedAt, loadProgress, updateStatus]);

  // 浮窗展开时同步当前时间（校准自然日停滞天数与底部同步时间），超过保鲜窗口或非就绪态自动静默刷新
  useEffect(() => {
    if (!isOpen || !userId || !isWeReadBound) {
      return;
    }

    const currentNow = Date.now();
    setNowMs(currentNow);

    const currentStatus = statusRef.current;
    const needsRefresh =
      currentStatus === 'unavailable' ||
      currentStatus === 'error' ||
      (currentStatus === 'ready' &&
        (snapshotRef.current === null ||
          currentNow - lastFetchedAtRef.current >= AUTO_REFRESH_STALE_MS));

    if (needsRefresh) {
      void loadProgress();
    }
  }, [isOpen, userId, isWeReadBound, loadProgress]);

  const entries = useMemo<readonly ReadingProgressEntry[]>(() => {
    if (!snapshot) {
      return [];
    }
    return snapshot.items.map((item) => ({
      item,
      stagnation: getStagnationInfo(
        getLocalCalendarDaysSince(item.lastReadAt, nowMs),
      ),
    }));
  }, [snapshot, nowMs]);

  const primaryEntry = entries[0] ?? null;
  const primaryProgress = primaryEntry
    ? Math.min(100, Math.max(0, primaryEntry.item.progress))
    : 0;

  const stagnantCount = useMemo(
    () => entries.filter((entry) => entry.stagnation.needsNudge).length,
    [entries],
  );

  const isKeyInvalid = status === 'key_invalid';

  const updatedAtLabel = useMemo(
    () => formatProgressUpdatedAtLabel(status, snapshot, nowMs),
    [status, snapshot, nowMs],
  );

  const toggle = useCallback(() => {
    setIsOpen((prev) => !prev);
  }, []);

  const close = useCallback((restoreFocus = false) => {
    setIsOpen(false);
    if (restoreFocus) {
      triggerRef.current?.focus();
    }
  }, []);

  const retry = useCallback(() => {
    void loadProgress();
  }, [loadProgress]);

  // 仅在浮卡展开时监听外部点击与 Escape 关闭
  useEffect(() => {
    if (!isOpen) {
      return;
    }

    const handlePointerDown = (event: PointerEvent) => {
      if (
        containerRef.current &&
        !containerRef.current.contains(event.target as Node)
      ) {
        setIsOpen(false);
      }
    };

    const handleKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        event.preventDefault();
        setIsOpen(false);
        triggerRef.current?.focus();
      }
    };

    document.addEventListener('pointerdown', handlePointerDown);
    document.addEventListener('keydown', handleKeyDown);
    return () => {
      document.removeEventListener('pointerdown', handlePointerDown);
      document.removeEventListener('keydown', handleKeyDown);
    };
  }, [isOpen]);

  return {
    status,
    entries,
    primaryProgress,
    stagnantCount,
    isKeyInvalid,
    isLoading,
    errorMessage,
    updatedAtLabel,
    isOpen,
    panelId,
    containerRef,
    triggerRef,
    toggle,
    close,
    retry,
  };
}
