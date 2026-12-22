import { useCallback, useEffect, useId, useRef, useState } from 'react';
import { isEditableElement } from '@/shared/lib';

export interface InfoDrawerController {
  isOpen: boolean;
  drawerId: string;
  triggerRef: React.RefObject<HTMLButtonElement>;
  close: (restoreFocus?: boolean) => void;
  toggle: () => void;
}

export function useInfoDrawer(): InfoDrawerController {
  const [isOpen, setIsOpen] = useState(false);
  const drawerId = useId();
  const triggerRef = useRef<HTMLButtonElement>(null);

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

  // 非输入态按 ] 快速开关资讯抽屉（关闭时恢复焦点至触发按钮）
  useEffect(() => {
    const handleShortcutKeyDown = (event: KeyboardEvent) => {
      if (
        event.key === ']' &&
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
    close,
    toggle,
  };
}
