import type React from 'react';
import { useCallback, useState } from 'react';
import type { MoveBookNoteOptions } from '@/entities/bookshelf';

export type NoteDropPosition = 'before' | 'after';

export interface CardDropTarget {
  noteId: string;
  position: NoteDropPosition;
}

interface UseNoteDragMoveOptions {
  onMove: (
    noteId: string,
    targetHeadingId: string,
    options?: MoveBookNoteOptions,
  ) => void;
}

function isInteractiveTarget(target: EventTarget | null): boolean {
  if (!(target instanceof Element)) {
    return false;
  }
  return Boolean(target.closest('button, a, input, textarea, select, label'));
}

function resolveDropPosition(
  event: React.DragEvent<HTMLElement>,
): NoteDropPosition {
  const rect = event.currentTarget.getBoundingClientRect();
  return event.clientY < rect.top + rect.height / 2 ? 'before' : 'after';
}

export function useNoteDragMove({ onMove }: UseNoteDragMoveOptions) {
  const [draggingNoteId, setDraggingNoteId] = useState<string | null>(null);
  const [dropHeadingId, setDropHeadingId] = useState<string | null>(null);
  const [dropCard, setDropCard] = useState<CardDropTarget | null>(null);

  const resetDragState = useCallback(() => {
    setDraggingNoteId(null);
    setDropHeadingId(null);
    setDropCard(null);
  }, []);

  const handleCardDragStart = useCallback(
    (noteId: string, event: React.DragEvent<HTMLElement>) => {
      if (isInteractiveTarget(event.target)) {
        event.preventDefault();
        return;
      }
      event.dataTransfer.effectAllowed = 'move';
      event.dataTransfer.setData('text/plain', noteId);
      setDraggingNoteId(noteId);
      setDropHeadingId(null);
      setDropCard(null);
    },
    [],
  );

  const handleCardDragOver = useCallback(
    (noteId: string, event: React.DragEvent<HTMLElement>) => {
      if (!draggingNoteId) {
        return;
      }
      event.preventDefault();
      event.stopPropagation();
      event.dataTransfer.dropEffect = 'move';

      if (noteId === draggingNoteId) {
        setDropCard(null);
        setDropHeadingId(null);
        return;
      }

      const position = resolveDropPosition(event);

      setDropHeadingId(null);
      setDropCard((prev) =>
        prev && prev.noteId === noteId && prev.position === position
          ? prev
          : { noteId, position },
      );
    },
    [draggingNoteId],
  );

  const handleCardDrop = useCallback(
    (
      targetNoteId: string,
      targetHeadingId: string,
      event: React.DragEvent<HTMLElement>,
    ) => {
      if (!draggingNoteId) {
        return;
      }
      event.preventDefault();
      event.stopPropagation();

      if (targetNoteId !== draggingNoteId) {
        onMove(draggingNoteId, targetHeadingId, {
          targetNoteId,
          position: resolveDropPosition(event),
        });
      }
      resetDragState();
    },
    [draggingNoteId, onMove, resetDragState],
  );

  const handleHeadingDragOver = useCallback(
    (headingId: string, event: React.DragEvent<HTMLElement>) => {
      if (!draggingNoteId) {
        return;
      }
      event.preventDefault();
      event.stopPropagation();
      event.dataTransfer.dropEffect = 'move';
      setDropCard(null);
      setDropHeadingId((prev) => (prev === headingId ? prev : headingId));
    },
    [draggingNoteId],
  );

  const handleHeadingDrop = useCallback(
    (headingId: string, event: React.DragEvent<HTMLElement>) => {
      if (!draggingNoteId) {
        return;
      }
      event.preventDefault();
      event.stopPropagation();
      onMove(draggingNoteId, headingId);
      resetDragState();
    },
    [draggingNoteId, onMove, resetDragState],
  );

  return {
    draggingNoteId,
    dropHeadingId,
    dropCard,
    handleCardDragStart,
    handleCardDragOver,
    handleCardDrop,
    handleHeadingDragOver,
    handleHeadingDrop,
    handleDragEnd: resetDragState,
  };
}
