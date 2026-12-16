import { useEffect, useRef, type RefObject } from 'react';

export interface UseDismissableLayerOptions {
  isOpen: boolean;
  containerRef: RefObject<HTMLElement>;
  onDismiss: (restoreFocus: boolean) => void;
}

/**
 * 仅在浮层展开时监听外部点击与 Escape 关闭，点击外部不强制回退焦点，按 Escape 时请求恢复焦点。
 */
export function useDismissableLayer({
  isOpen,
  containerRef,
  onDismiss,
}: UseDismissableLayerOptions): void {
  const onDismissRef = useRef(onDismiss);
  onDismissRef.current = onDismiss;

  useEffect(() => {
    if (!isOpen) {
      return;
    }

    const handlePointerDown = (event: PointerEvent) => {
      if (
        containerRef.current &&
        !containerRef.current.contains(event.target as Node)
      ) {
        onDismissRef.current(false);
      }
    };

    const handleKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        event.preventDefault();
        onDismissRef.current(true);
      }
    };

    document.addEventListener('pointerdown', handlePointerDown);
    document.addEventListener('keydown', handleKeyDown);
    return () => {
      document.removeEventListener('pointerdown', handlePointerDown);
      document.removeEventListener('keydown', handleKeyDown);
    };
  }, [isOpen, containerRef]);
}
