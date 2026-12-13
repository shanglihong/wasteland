import { useCallback, useEffect, useId, useMemo, useRef, useState } from 'react';
import {
  SEED_READING_PROGRESS_ITEMS,
  getStagnationInfo,
  type ReadingProgressItem,
  type StagnationInfo,
} from '@/entities/reading-progress';

export interface ReadingProgressEntry {
  item: ReadingProgressItem;
  stagnation: StagnationInfo;
}

export interface ReadingProgressWidgetState {
  entries: readonly ReadingProgressEntry[];
  primaryProgress: number;
  primaryBookTitle: string | null;
  stagnantCount: number;
  isOpen: boolean;
  panelId: string;
  containerRef: React.RefObject<HTMLDivElement>;
  triggerRef: React.RefObject<HTMLButtonElement>;
  toggle: () => void;
  close: (restoreFocus?: boolean) => void;
}

export function useReadingProgress(): ReadingProgressWidgetState {
  const [isOpen, setIsOpen] = useState(false);

  const panelId = useId();
  const containerRef = useRef<HTMLDivElement>(null);
  const triggerRef = useRef<HTMLButtonElement>(null);

  const entries = useMemo<readonly ReadingProgressEntry[]>(
    () =>
      SEED_READING_PROGRESS_ITEMS.map((item) => ({
        item,
        stagnation: getStagnationInfo(item.daysSinceLastRead),
      })),
    [],
  );

  const primaryEntry = entries[0] ?? null;
  const primaryProgress = primaryEntry
    ? Math.min(100, Math.max(0, primaryEntry.item.progress))
    : 0;
  const primaryBookTitle = primaryEntry ? primaryEntry.item.title : null;

  const stagnantCount = useMemo(
    () => entries.filter((entry) => entry.stagnation.needsNudge).length,
    [entries],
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
    entries,
    primaryProgress,
    primaryBookTitle,
    stagnantCount,
    isOpen,
    panelId,
    containerRef,
    triggerRef,
    toggle,
    close,
  };
}
