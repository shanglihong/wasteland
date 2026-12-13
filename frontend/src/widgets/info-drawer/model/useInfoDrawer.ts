import { useCallback, useEffect, useId, useRef, useState } from 'react';

function isEditableElement(element: Element | null): boolean {
  if (!(element instanceof HTMLElement)) {
    return false;
  }
  const tagName = element.tagName;
  return (
    tagName === 'INPUT' ||
    tagName === 'TEXTAREA' ||
    tagName === 'SELECT' ||
    element.isContentEditable
  );
}

export interface InfoDrawerController {
  isOpen: boolean;
  drawerId: string;
  triggerRef: React.RefObject<HTMLButtonElement>;
  open: () => void;
  close: (restoreFocus?: boolean) => void;
  toggle: () => void;
}

export function useInfoDrawer(): InfoDrawerController {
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

  // 非输入态按 ] 快速开关资讯抽屉
  useEffect(() => {
    const handleShortcutKeyDown = (event: KeyboardEvent) => {
      if (
        event.key === ']' &&
        !event.metaKey &&
        !event.ctrlKey &&
        !event.altKey &&
        !isEditableElement(document.activeElement)
      ) {
        event.preventDefault();
        toggle();
      }
    };

    document.addEventListener('keydown', handleShortcutKeyDown);
    return () => {
      document.removeEventListener('keydown', handleShortcutKeyDown);
    };
  }, [toggle]);

  return {
    isOpen,
    drawerId,
    triggerRef,
    open,
    close,
    toggle,
  };
}
