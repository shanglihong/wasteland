import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { getHomeWallpaperSlots } from '@/shared/config';

const STORAGE_KEY = 'wasteland:wallpaper-slot';
const CROSSFADE_COMMIT_MS = 500;
const FEEDBACK_AUTO_DISMISS_MS = 4000;

interface StoredWallpaperSlot {
  date: string;
  index: number;
}

function getLocalDateKey(): string {
  const now = new Date();
  const year = now.getFullYear();
  const month = String(now.getMonth() + 1).padStart(2, '0');
  const day = String(now.getDate()).padStart(2, '0');
  return `${year}-${month}-${day}`;
}

function readStoredSlotIndex(slotCount: number): number {
  if (typeof window === 'undefined' || slotCount <= 0) {
    return 0;
  }

  try {
    const raw = window.localStorage.getItem(STORAGE_KEY);
    if (!raw) {
      return 0;
    }

    const parsed = JSON.parse(raw) as Partial<StoredWallpaperSlot>;
    if (
      parsed.date === getLocalDateKey() &&
      typeof parsed.index === 'number' &&
      Number.isInteger(parsed.index) &&
      parsed.index >= 0 &&
      parsed.index < slotCount
    ) {
      return parsed.index;
    }
  } catch {
    return 0;
  }

  return 0;
}

function writeStoredSlotIndex(index: number): void {
  if (typeof window === 'undefined') {
    return;
  }

  try {
    const payload: StoredWallpaperSlot = {
      date: getLocalDateKey(),
      index,
    };
    window.localStorage.setItem(STORAGE_KEY, JSON.stringify(payload));
  } catch {
    // 隐私模式或存储受限时静默忽略
  }
}

function prefersReducedMotion(): boolean {
  if (typeof window === 'undefined' || !window.matchMedia) {
    return false;
  }
  return window.matchMedia('(prefers-reduced-motion: reduce)').matches;
}

export interface DailyWallpaperState {
  displayedUrl: string | null;
  pendingUrl: string | null;
  isPendingReady: boolean;
  hasWallpaper: boolean;
  isSwitching: boolean;
  canSwitch: boolean;
  errorMessage: string | null;
  pendingImgRef: React.RefObject<HTMLImageElement>;
  handlePendingLoad: () => void;
  handlePendingError: () => void;
  switchWallpaper: () => void;
  dismissError: () => void;
}

export function useDailyWallpaper(): DailyWallpaperState {
  const slots = useMemo(() => getHomeWallpaperSlots(), []);
  const initialSlotIndex = useMemo(
    () => readStoredSlotIndex(slots.length),
    [slots.length],
  );

  const [activeSlotIndex, setActiveSlotIndex] = useState(initialSlotIndex);
  const [displayedUrl, setDisplayedUrl] = useState<string | null>(null);
  const [pendingSlotIndex, setPendingSlotIndex] = useState<number | null>(
    slots.length > 0 ? initialSlotIndex : null,
  );
  const [candidateIndex, setCandidateIndex] = useState(0);
  const [isPendingReady, setIsPendingReady] = useState(false);
  const [isManualSwitching, setIsManualSwitching] = useState(false);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);

  const pendingImgRef = useRef<HTMLImageElement>(null);

  const pendingCandidates =
    pendingSlotIndex !== null ? slots[pendingSlotIndex] ?? [] : [];
  const pendingUrl =
    pendingSlotIndex !== null && candidateIndex < pendingCandidates.length
      ? pendingCandidates[candidateIndex]
      : null;

  const advanceCandidateOrFail = useCallback(
    (failedUrl: string) => {
      setIsPendingReady(false);

      if (pendingSlotIndex === null) {
        return;
      }

      const candidates = slots[pendingSlotIndex] ?? [];
      if (candidates[candidateIndex] !== failedUrl) {
        return;
      }

      if (candidateIndex + 1 < candidates.length) {
        setCandidateIndex((prev) => prev + 1);
        return;
      }

      setPendingSlotIndex(null);
      setCandidateIndex(0);

      if (isManualSwitching) {
        setIsManualSwitching(false);
        setErrorMessage('壁纸加载失败，已保留当前背景');
      }
    },
    [candidateIndex, isManualSwitching, pendingSlotIndex, slots],
  );

  const handlePendingLoad = useCallback(() => {
    if (!pendingUrl || pendingSlotIndex === null) {
      return;
    }

    if (pendingUrl === displayedUrl) {
      setActiveSlotIndex(pendingSlotIndex);
      writeStoredSlotIndex(pendingSlotIndex);
      setPendingSlotIndex(null);
      setCandidateIndex(0);
      setIsPendingReady(false);
      setIsManualSwitching(false);
      return;
    }

    setIsPendingReady(true);
  }, [displayedUrl, pendingSlotIndex, pendingUrl]);

  const handlePendingError = useCallback(() => {
    if (pendingUrl) {
      advanceCandidateOrFail(pendingUrl);
    }
  }, [advanceCandidateOrFail, pendingUrl]);

  // 缓存命中时 img 可能在事件绑定前已完成解码
  useEffect(() => {
    const img = pendingImgRef.current;
    if (isPendingReady || !pendingUrl || !img || !img.complete) {
      return;
    }

    if (img.naturalWidth > 0) {
      handlePendingLoad();
    } else {
      advanceCandidateOrFail(pendingUrl);
    }
  }, [advanceCandidateOrFail, handlePendingLoad, isPendingReady, pendingUrl]);

  // 上层淡入完成后无缝交接到底层
  useEffect(() => {
    if (!isPendingReady || !pendingUrl || pendingSlotIndex === null) {
      return;
    }

    const commit = () => {
      setDisplayedUrl(pendingUrl);
      setActiveSlotIndex(pendingSlotIndex);
      writeStoredSlotIndex(pendingSlotIndex);
      setPendingSlotIndex(null);
      setCandidateIndex(0);
      setIsPendingReady(false);
      setIsManualSwitching(false);
    };

    if (prefersReducedMotion()) {
      commit();
      return;
    }

    const timer = window.setTimeout(commit, CROSSFADE_COMMIT_MS);
    return () => {
      window.clearTimeout(timer);
    };
  }, [isPendingReady, pendingSlotIndex, pendingUrl]);

  useEffect(() => {
    if (!errorMessage) {
      return;
    }

    const timer = window.setTimeout(() => {
      setErrorMessage(null);
    }, FEEDBACK_AUTO_DISMISS_MS);

    return () => {
      window.clearTimeout(timer);
    };
  }, [errorMessage]);

  const switchWallpaper = useCallback(() => {
    if (slots.length <= 1 || isManualSwitching) {
      return;
    }

    const baseSlotIndex =
      pendingSlotIndex !== null ? pendingSlotIndex : activeSlotIndex;
    const nextSlotIndex = (baseSlotIndex + 1) % slots.length;

    setIsManualSwitching(true);
    setErrorMessage(null);
    setIsPendingReady(false);
    setCandidateIndex(0);
    setPendingSlotIndex(nextSlotIndex);
  }, [activeSlotIndex, isManualSwitching, pendingSlotIndex, slots.length]);

  const dismissError = useCallback(() => {
    setErrorMessage(null);
  }, []);

  return {
    displayedUrl,
    pendingUrl,
    isPendingReady,
    hasWallpaper: displayedUrl !== null || isPendingReady,
    isSwitching: isManualSwitching,
    canSwitch: slots.length > 1,
    errorMessage,
    pendingImgRef,
    handlePendingLoad,
    handlePendingError,
    switchWallpaper,
    dismissError,
  };
}
