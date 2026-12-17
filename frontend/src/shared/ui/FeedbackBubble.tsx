import React from 'react';
import { CloseIcon } from './Icons';
import './FeedbackBubble.css';

export type FeedbackTone = 'info' | 'success' | 'error';

export interface FeedbackBubbleProps {
  message: string;
  tone?: FeedbackTone;
  multiline?: boolean;
  animated?: boolean;
  onClose?: () => void;
  closeLabel?: string;
  className?: string;
}

export const FeedbackBubble: React.FC<FeedbackBubbleProps> = ({
  message,
  tone = 'info',
  multiline = false,
  animated = true,
  onClose,
  closeLabel = '关闭提示',
  className,
}) => {
  const isError = tone === 'error';
  const classes = [
    'feedback-bubble',
    `feedback-bubble--${tone}`,
    multiline ? 'feedback-bubble--multiline' : '',
    !animated ? 'feedback-bubble--static' : '',
    onClose ? 'is-dismissible' : '',
    className ?? '',
  ]
    .filter(Boolean)
    .join(' ');

  return (
    <div
      className={classes}
      role={isError ? 'alert' : 'status'}
      aria-atomic="true"
    >
      <span className="feedback-bubble-dot" aria-hidden="true" />
      <span className="feedback-bubble-text">{message}</span>
      {onClose && (
        <button
          type="button"
          className="feedback-bubble-close"
          onClick={onClose}
          aria-label={closeLabel}
        >
          <CloseIcon size={12} />
        </button>
      )}
    </div>
  );
};
