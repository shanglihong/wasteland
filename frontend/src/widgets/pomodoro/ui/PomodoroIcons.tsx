import React from 'react';
import type { IconProps } from '@/shared/ui';

export const ExpandIcon: React.FC<IconProps> = ({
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
      d="M14.5 4.5H19.5V9.5M19.5 4.5L13.75 10.25M9.5 19.5H4.5V14.5M4.5 19.5L10.25 13.75"
      stroke="currentColor"
      strokeWidth={strokeWidth}
      strokeLinecap="round"
      strokeLinejoin="round"
    />
  </svg>
);

export const MinimizeIcon: React.FC<IconProps> = ({
  size = 19,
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
      d="M14.25 9.75H19.25M14.25 9.75V4.75M14.25 9.75L19.75 4.25M9.75 14.25H4.75M9.75 14.25V19.25M9.75 14.25L4.25 19.75"
      stroke="currentColor"
      strokeWidth={strokeWidth}
      strokeLinecap="round"
      strokeLinejoin="round"
    />
  </svg>
);

export const ResetIcon: React.FC<IconProps> = ({
  size = 19,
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
      d="M4.5 9.5V4.75M4.5 9.5H9.25M5.1 9.1A7.5 7.5 0 1 1 5.05 15.2"
      stroke="currentColor"
      strokeWidth={strokeWidth}
      strokeLinecap="round"
      strokeLinejoin="round"
    />
  </svg>
);

export const PauseIcon: React.FC<IconProps> = ({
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
    <rect
      x="6.25"
      y="5"
      width="3.75"
      height="14"
      rx="1.5"
      stroke="currentColor"
      strokeWidth={strokeWidth}
    />
    <rect
      x="14"
      y="5"
      width="3.75"
      height="14"
      rx="1.5"
      stroke="currentColor"
      strokeWidth={strokeWidth}
    />
  </svg>
);

export const PlayIcon: React.FC<IconProps> = ({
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
      d="M7.5 5.45C7.5 4.75 8.27 4.32 8.87 4.68L18.45 10.48C19.03 10.83 19.03 11.67 18.45 12.02L8.87 17.82C8.27 18.18 7.5 17.75 7.5 17.05V5.45Z"
      stroke="currentColor"
      strokeWidth={strokeWidth}
      strokeLinecap="round"
      strokeLinejoin="round"
    />
  </svg>
);

export const VolumeOnIcon: React.FC<IconProps> = ({
  size = 19,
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
      d="M4.5 9.25H7.8L12.5 5.25V18.75L7.8 14.75H4.5A1.25 1.25 0 0 1 3.25 13.5V10.5A1.25 1.25 0 0 1 4.5 9.25Z"
      stroke="currentColor"
      strokeWidth={strokeWidth}
      strokeLinecap="round"
      strokeLinejoin="round"
    />
    <path
      d="M15.75 8.75C17.15 10.15 17.15 13.85 15.75 15.25M18.35 6.35C20.9 8.9 20.9 15.1 18.35 17.65"
      stroke="currentColor"
      strokeWidth={strokeWidth}
      strokeLinecap="round"
    />
  </svg>
);

export const VolumeOffIcon: React.FC<IconProps> = ({
  size = 19,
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
      d="M4.5 9.25H7.8L12.5 5.25V18.75L7.8 14.75H4.5A1.25 1.25 0 0 1 3.25 13.5V10.5A1.25 1.25 0 0 1 4.5 9.25Z"
      stroke="currentColor"
      strokeWidth={strokeWidth}
      strokeLinecap="round"
      strokeLinejoin="round"
    />
    <path
      d="M16 9.25L20.5 13.75M20.5 9.25L16 13.75"
      stroke="currentColor"
      strokeWidth={strokeWidth}
      strokeLinecap="round"
    />
  </svg>
);

export const DismissIcon: React.FC<IconProps> = ({
  size = 19,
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
      d="M6.25 6.25L17.75 17.75M17.75 6.25L6.25 17.75"
      stroke="currentColor"
      strokeWidth={strokeWidth}
      strokeLinecap="round"
    />
  </svg>
);
