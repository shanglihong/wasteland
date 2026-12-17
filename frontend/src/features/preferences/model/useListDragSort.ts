import type React from 'react';
import { useCallback, useState } from 'react';

export type DropPosition = 'before' | 'after';

interface DropTarget {
  index: number;
  position: DropPosition;
}

interface UseListDragSortOptions {
  disabled: boolean;
  itemCount: number;
  onReorder: (fromIndex: number, toIndex: number) => void;
}

function isInteractiveTarget(target: EventTarget | null): boolean {
  if (!(target instanceof Element)) {
    return false;
  }
  return Boolean(target.closest('button, a, input, textarea, select, label'));
}

export function useListDragSort({
  disabled,
  itemCount,
  onReorder,
}: UseListDragSortOptions) {
  const [draggingIndex, setDraggingIndex] = useState<number | null>(null);
  const [dropTarget, setDropTarget] = useState<DropTarget | null>(null);

  const resetDragState = useCallback(() => {
    setDraggingIndex(null);
    setDropTarget(null);
  }, []);

  const handleDragStart = useCallback(
    (index: number, event: React.DragEvent<HTMLElement>) => {
      if (disabled || itemCount <= 1 || isInteractiveTarget(event.target)) {
        event.preventDefault();
        return;
      }
      event.dataTransfer.effectAllowed = 'move';
      event.dataTransfer.setData('text/plain', String(index));
      setDraggingIndex(index);
      setDropTarget(null);
    },
    [disabled, itemCount],
  );

  const handleDragOver = useCallback(
    (index: number, event: React.DragEvent<HTMLElement>) => {
      if (disabled || draggingIndex === null) {
        return;
      }
      event.preventDefault();
      event.dataTransfer.dropEffect = 'move';

      if (index === draggingIndex) {
        setDropTarget(null);
        return;
      }

      const rect = event.currentTarget.getBoundingClientRect();
      const position: DropPosition =
        event.clientY < rect.top + rect.height / 2 ? 'before' : 'after';

      // 相邻无实际位移位置不展示插入线，避免误导
      if (
        (position === 'before' && index === draggingIndex + 1) ||
        (position === 'after' && index === draggingIndex - 1)
      ) {
        setDropTarget(null);
        return;
      }

      setDropTarget((prev) =>
        prev && prev.index === index && prev.position === position
          ? prev
          : { index, position },
      );
    },
    [disabled, draggingIndex],
  );

  const handleDrop = useCallback(
    (index: number, event: React.DragEvent<HTMLElement>) => {
      event.preventDefault();
      if (disabled || draggingIndex === null) {
        resetDragState();
        return;
      }

      const rect = event.currentTarget.getBoundingClientRect();
      const position: DropPosition =
        event.clientY < rect.top + rect.height / 2 ? 'before' : 'after';

      let targetIndex = position === 'before' ? index : index + 1;
      if (draggingIndex < targetIndex) {
        targetIndex -= 1;
      }
      const clampedTarget = Math.max(0, Math.min(itemCount - 1, targetIndex));

      if (clampedTarget !== draggingIndex) {
        onReorder(draggingIndex, clampedTarget);
      }

      resetDragState();
    },
    [disabled, draggingIndex, itemCount, onReorder, resetDragState],
  );

  const handleDragEnd = useCallback(() => {
    resetDragState();
  }, [resetDragState]);

  const getItemDragProps = useCallback(
    (index: number) => ({
      draggable: !disabled && itemCount > 1,
      onDragStart: (event: React.DragEvent<HTMLElement>) =>
        handleDragStart(index, event),
      onDragOver: (event: React.DragEvent<HTMLElement>) =>
        handleDragOver(index, event),
      onDrop: (event: React.DragEvent<HTMLElement>) => handleDrop(index, event),
      onDragEnd: handleDragEnd,
    }),
    [
      disabled,
      handleDragEnd,
      handleDragOver,
      handleDragStart,
      handleDrop,
      itemCount,
    ],
  );

  const getItemDragClassName = useCallback(
    (index: number): string => {
      if (draggingIndex === index) {
        return ' is-dragging';
      }
      if (dropTarget?.index === index) {
        return dropTarget.position === 'before'
          ? ' is-drop-before'
          : ' is-drop-after';
      }
      return '';
    },
    [draggingIndex, dropTarget],
  );

  return {
    isDragging: draggingIndex !== null,
    getItemDragProps,
    getItemDragClassName,
  };
}
