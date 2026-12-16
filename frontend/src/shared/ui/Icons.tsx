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
