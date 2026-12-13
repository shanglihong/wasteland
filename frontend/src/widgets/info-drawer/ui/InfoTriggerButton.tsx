import { forwardRef } from 'react';
import './InfoTriggerButton.css';

export interface InfoTriggerButtonProps {
  isOpen: boolean;
  controlsId: string;
  onClick: () => void;
}

export const InfoTriggerButton = forwardRef<
  HTMLButtonElement,
  InfoTriggerButtonProps
>(function InfoTriggerButton({ isOpen, controlsId, onClick }, ref) {
  return (
    <button
      ref={ref}
      type="button"
      className={`info-trigger-btn${isOpen ? ' is-open' : ''}`}
      onClick={onClick}
      aria-expanded={isOpen}
      aria-controls={isOpen ? controlsId : undefined}
      aria-haspopup="dialog"
      aria-label={isOpen ? '关闭资讯抽屉' : '打开资讯抽屉'}
      title={isOpen ? '关闭资讯（快捷键 ]）' : '资讯（快捷键 ]）'}
    >
      <svg
        className="info-trigger-icon"
        width="19"
        height="19"
        viewBox="0 0 24 24"
        fill="none"
        aria-hidden="true"
      >
        <rect
          x="4"
          y="4.5"
          width="16"
          height="15"
          rx="3"
          stroke="currentColor"
          strokeWidth="1.65"
        />
        <path
          d="M8 9.2H16M8 12.6H16M8 16H12.8"
          stroke="currentColor"
          strokeWidth="1.65"
          strokeLinecap="round"
        />
      </svg>
    </button>
  );
});
