import React, { useId, useRef } from 'react';
import { useModalDialog } from '@/shared/lib';
import { CloseIcon } from '@/shared/ui';
import './BookshelfModal.css';

export interface ShelfModalProps {
  isOpen: boolean;
  title: string;
  headerExtra?: React.ReactNode;
  closeLabel: string;
  panelClassName?: string;
  bodyClassName?: string;
  footerClassName?: string;
  footer?: React.ReactNode;
  onClose: () => void;
  children: React.ReactNode;
}

export const ShelfModal: React.FC<ShelfModalProps> = ({
  isOpen,
  title,
  headerExtra,
  closeLabel,
  panelClassName,
  bodyClassName,
  footerClassName,
  footer,
  onClose,
  children,
}) => {
  const titleId = useId();
  const panelRef = useRef<HTMLDivElement>(null);

  useModalDialog({
    isOpen,
    panelRef,
    onEscape: onClose,
  });

  if (!isOpen) {
    return null;
  }

  return (
    <div className="shelf-modal-root">
      <div
        className="shelf-modal-backdrop"
        aria-hidden="true"
        onClick={onClose}
      />
      <div
        ref={panelRef}
        role="dialog"
        aria-modal="true"
        aria-labelledby={titleId}
        tabIndex={-1}
        className={`shelf-modal-panel${panelClassName ? ` ${panelClassName}` : ''}`}
      >
        <header className="shelf-modal-header">
          <div className="shelf-modal-title-group">
            <h2 id={titleId} className="shelf-modal-title">
              {title}
            </h2>
            {headerExtra}
          </div>
          <button
            type="button"
            className="shelf-modal-close"
            onClick={onClose}
            aria-label={closeLabel}
            title="关闭"
          >
            <CloseIcon />
          </button>
        </header>

        <div
          className={`shelf-modal-body${bodyClassName ? ` ${bodyClassName}` : ''}`}
        >
          {children}
        </div>

        {footer && (
          <footer
            className={`shelf-modal-footer${footerClassName ? ` ${footerClassName}` : ''}`}
          >
            {footer}
          </footer>
        )}
      </div>
    </div>
  );
};
