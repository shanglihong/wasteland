import { useCallback, useEffect, useId, useRef, useState } from 'react';
import { isEditableElement } from '@/shared/lib';

export interface ScratchNotesDrawerController {
  isOpen: boolean;
  drawerId: string;
  triggerRef: React.RefObject<HTMLButtonElement>;
  open: () => void;
  close: (restoreFocus?: boolean) => void;
  toggle: () => void;
}

export function useScratchNotesDrawer(): ScratchNotesDrawerController {
  const [isOpen, setIsOpen] = useState(false);
  const drawerId = useId();
  const triggerRef = useRef<HTMLButtonElement>(null);

  const open = useCallback(() => {
    setIsOpen(true);
  }, []);

  const close = useCallback((restoreFocus = false) => {
    setIsOpen(false);
    if (restoreFocus) {
      window.requestAnimationFrame(() => {
        triggerRef.current?.focus();
      });
    }
  }, []);

  const toggle = useCallback(() => {
    setIsOpen((prev) => !prev);
  }, []);

  const isOpenRef = useRef(isOpen);
  isOpenRef.current = isOpen;

  // 非输入态按 [ 或 n 快速开关左侧闪念盒抽屉（与右侧 ] 对称）
  useEffect(() => {
    const handleShortcutKeyDown = (event: KeyboardEvent) => {
      if (
        (event.key === '[' || event.key === 'n' || event.key === 'N') &&
        !event.metaKey &&
        !event.ctrlKey &&
        !event.altKey &&
        !isEditableElement(document.activeElement)
      ) {
        if (
          !isOpenRef.current &&
          document.querySelector('[role="dialog"][aria-modal="true"]')
        ) {
          return;
        }
        event.preventDefault();
        if (isOpenRef.current) {
          close(true);
        } else {
          setIsOpen(true);
        }
      }
    };

    document.addEventListener('keydown', handleShortcutKeyDown);
    return () => {
      document.removeEventListener('keydown', handleShortcutKeyDown);
    };
  }, [close]);

  return {
    isOpen,
    drawerId,
    triggerRef,
    open,
    close,
    toggle,
  };
}
