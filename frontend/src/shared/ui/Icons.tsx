import React from 'react';

export interface IconProps {
  size?: number;
  className?: string;
  strokeWidth?: number;
}

export const CloseIcon: React.FC<IconProps> = ({
  size = 14,
  className,
  strokeWidth = 1.6,
}) => (
  <svg
    className={className}
    width={size}
    height={size}
    viewBox="0 0 16 16"
    fill="none"
    aria-hidden="true"
  >
    <path
      d="M4.25 4.25L11.75 11.75M11.75 4.25L4.25 11.75"
      stroke="currentColor"
      strokeWidth={strokeWidth}
      strokeLinecap="round"
    />
  </svg>
);

export const ExternalLinkIcon: React.FC<IconProps> = ({
  size = 12,
  className,
  strokeWidth = 1.5,
}) => (
  <svg
    className={className}
    width={size}
    height={size}
    viewBox="0 0 16 16"
    fill="none"
    aria-hidden="true"
  >
    <path
      d="M5.5 10.5L11 5M11 5H6.5M11 5V9.5"
      stroke="currentColor"
      strokeWidth={strokeWidth}
      strokeLinecap="round"
      strokeLinejoin="round"
    />
  </svg>
);

export const ScratchNoteIcon: React.FC<IconProps> = ({
  size = 18,
  className,
  strokeWidth = 1.65,
}) => (
  <svg
    className={className}
    width={size}
    height={size}
    viewBox="0 0 24 24"
    fill="none"
    aria-hidden="true"
  >
    <path
      d="M16.2 3.8a2.2 2.2 0 0 1 3.1 3.1L8.1 18.1 4 19.2l1.1-4.1L16.2 3.8Z"
      fill="rgba(56, 189, 248, 0.24)"
      stroke="#7DD3FC"
      strokeWidth={strokeWidth}
      strokeLinecap="round"
      strokeLinejoin="round"
    />
    <path
      d="M14.2 5.8L17.3 8.9"
      stroke="#38BDF8"
      strokeWidth={strokeWidth}
      strokeLinecap="round"
    />
    <path
      d="M12.5 19.6H20"
      stroke="#38BDF8"
      strokeWidth={strokeWidth}
      strokeLinecap="round"
      strokeOpacity="0.85"
    />
    <path
      d="M6.2 4.4V7.2M4.8 5.8H7.6"
      stroke="#FCD34D"
      strokeWidth="1.5"
      strokeLinecap="round"
    />
  </svg>
);

export const DailyGoalIcon: React.FC<IconProps> = ({
  size = 18,
  className,
  strokeWidth = 1.65,
}) => (
  <svg
    className={className}
    width={size}
    height={size}
    viewBox="0 0 24 24"
    fill="none"
    aria-hidden="true"
  >
    <circle
      cx="12"
      cy="12"
      r="8.8"
      fill="rgba(251, 191, 36, 0.18)"
      stroke="#FCD34D"
      strokeWidth={strokeWidth}
    />
    <circle
      cx="12"
      cy="12"
      r="5.1"
      fill="rgba(251, 113, 133, 0.22)"
      stroke="#FB7185"
      strokeWidth={strokeWidth}
    />
    <circle cx="12" cy="12" r="2" fill="#FDA4AF" />
  </svg>
);
