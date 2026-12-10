import React from 'react';
import './FeedbackBubble.css';

export type FeedbackTone = 'info' | 'error';

export interface FeedbackBubbleProps {
  message: string;
  tone?: FeedbackTone;
  onClose?: () => void;
  closeLabel?: string;
  className?: string;
}

export const FeedbackBubble: React.FC<FeedbackBubbleProps> = ({
  message,
  tone = 'info',
  onClose,
  closeLabel = '关闭提示',
  className,
}) => {
  const isError = tone === 'error';
  const classes = [
    'feedback-bubble',
    `feedback-bubble--${tone}`,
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
          <svg
            width="12"
            height="12"
            viewBox="0 0 24 24"
            fill="none"
            aria-hidden="true"
          >
            <path
              d="M6.5 6.5L17.5 17.5M17.5 6.5L6.5 17.5"
              stroke="currentColor"
              strokeWidth="2"
              strokeLinecap="round"
            />
          </svg>
        </button>
      )}
    </div>
  );
};
