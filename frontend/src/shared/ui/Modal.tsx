import React, { useId, useRef } from 'react';
import { useModalDialog } from '@/shared/lib';
import { CloseIcon } from './Icons';
import './Modal.css';

export type ModalSize = 'sm' | 'md' | 'lg';

export interface ModalProps {
  isOpen: boolean;
  title: string;
  subtitle?: React.ReactNode;
  headerExtra?: React.ReactNode;
  size?: ModalSize;
  closeLabel?: string;
  panelClassName?: string;
  bodyClassName?: string;
  footer?: React.ReactNode;
  onClose: () => void;
  children: React.ReactNode;
}

export const Modal: React.FC<ModalProps> = ({
  isOpen,
  title,
  subtitle,
  headerExtra,
  size = 'md',
  closeLabel = '关闭弹窗',
  panelClassName,
  bodyClassName,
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
    <div className="ui-modal-root">
      <div
        className="ui-modal-backdrop"
        aria-hidden="true"
        onClick={onClose}
      />
      <div
        ref={panelRef}
        role="dialog"
        aria-modal="true"
        aria-labelledby={titleId}
        tabIndex={-1}
        className={`ui-modal-panel ui-modal-panel--${size}${panelClassName ? ` ${panelClassName}` : ''}`}
      >
        <header className="ui-modal-header">
          <div className="ui-modal-title-group">
            <h2 id={titleId} className="ui-modal-title">
              {title}
            </h2>
            {typeof subtitle === 'string' ? (
              <p className="ui-modal-subtitle">{subtitle}</p>
            ) : (
              subtitle
            )}
            {headerExtra}
          </div>
          <button
            type="button"
            className="ui-modal-close"
            onClick={onClose}
            aria-label={closeLabel}
            title="关闭"
          >
            <CloseIcon />
          </button>
        </header>

        <div
          className={`ui-modal-body${bodyClassName ? ` ${bodyClassName}` : ''}`}
        >
          {children}
        </div>

        {footer && <footer className="ui-modal-footer">{footer}</footer>}
      </div>
    </div>
  );
};
