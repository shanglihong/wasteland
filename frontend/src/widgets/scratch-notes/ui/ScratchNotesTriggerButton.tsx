import { forwardRef } from 'react';
import { ScratchNoteIcon } from '@/shared/ui';
import { useScratchNotes } from '@/entities/scratch-note';
import './ScratchNotesTriggerButton.css';

export interface ScratchNotesTriggerButtonProps {
  isOpen: boolean;
  controlsId: string;
  onClick: () => void;
}

export const ScratchNotesTriggerButton = forwardRef<
  HTMLButtonElement,
  ScratchNotesTriggerButtonProps
>(function ScratchNotesTriggerButton({ isOpen, controlsId, onClick }, ref) {
  const notes = useScratchNotes();
  const count = notes.length;

  if (count === 0 && !isOpen) {
    return null;
  }

  return (
    <button
      ref={ref}
      type="button"
      className={`scratch-notes-trigger-btn${isOpen ? ' is-open' : ''}${count > 0 ? ' has-count' : ''}`}
      onClick={onClick}
      aria-expanded={isOpen}
      aria-controls={isOpen ? controlsId : undefined}
      aria-haspopup="dialog"
      aria-label={
        isOpen
          ? '关闭闪念盒'
          : count > 0
            ? `打开闪念盒（共 ${count} 条）`
            : '打开闪念盒'
      }
    >
      <ScratchNoteIcon className="scratch-notes-trigger-icon" />
      <span className="scratch-notes-trigger-label">闪念</span>
      {count > 0 && (
        <span className="scratch-notes-trigger-count" aria-hidden="true">
          {count > 99 ? '99+' : count}
        </span>
      )}
    </button>
  );
});
