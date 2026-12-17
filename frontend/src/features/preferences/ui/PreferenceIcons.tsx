import React from 'react';

interface PreferenceIconProps {
  size?: number;
  className?: string;
}

export const GripIcon: React.FC<PreferenceIconProps> = ({
  size = 14,
  className,
}) => (
  <svg
    className={className}
    width={size}
    height={size}
    viewBox="0 0 16 16"
    fill="none"
    aria-hidden="true"
  >
    <circle cx="5.5" cy="3.75" r="1.15" fill="currentColor" />
    <circle cx="10.5" cy="3.75" r="1.15" fill="currentColor" />
    <circle cx="5.5" cy="8" r="1.15" fill="currentColor" />
    <circle cx="10.5" cy="8" r="1.15" fill="currentColor" />
    <circle cx="5.5" cy="12.25" r="1.15" fill="currentColor" />
    <circle cx="10.5" cy="12.25" r="1.15" fill="currentColor" />
  </svg>
);

export const ArrowUpIcon: React.FC<PreferenceIconProps> = ({
  size = 14,
  className,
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
      d="M8 12.25V3.75M4.5 7.25L8 3.75L11.5 7.25"
      stroke="currentColor"
      strokeWidth="1.5"
      strokeLinecap="round"
      strokeLinejoin="round"
    />
  </svg>
);

export const ArrowDownIcon: React.FC<PreferenceIconProps> = ({
  size = 14,
  className,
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
      d="M8 3.75V12.25M4.5 8.75L8 12.25L11.5 8.75"
      stroke="currentColor"
      strokeWidth="1.5"
      strokeLinecap="round"
      strokeLinejoin="round"
    />
  </svg>
);

export const EditIcon: React.FC<PreferenceIconProps> = ({
  size = 14,
  className,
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
      d="M11.35 2.65a1.55 1.55 0 0 1 2.2 2.2L6.1 12.3l-3 .75.75-3 7.5-7.4Z"
      stroke="currentColor"
      strokeWidth="1.45"
      strokeLinecap="round"
      strokeLinejoin="round"
    />
  </svg>
);

export const TrashIcon: React.FC<PreferenceIconProps> = ({
  size = 14,
  className,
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
      d="M3 4.5H13M6.25 4.5V3.25C6.25 2.84 6.59 2.5 7 2.5H9C9.41 2.5 9.75 2.84 9.75 3.25V4.5M4.5 4.5L5.1 12.55C5.15 13.08 5.59 13.5 6.12 13.5H9.88C10.41 13.5 10.85 13.08 10.9 12.55L11.5 4.5"
      stroke="currentColor"
      strokeWidth="1.45"
      strokeLinecap="round"
      strokeLinejoin="round"
    />
  </svg>
);

export const PlusIcon: React.FC<PreferenceIconProps> = ({
  size = 14,
  className,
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
      d="M8 3.25V12.75M3.25 8H12.75"
      stroke="currentColor"
      strokeWidth="1.6"
      strokeLinecap="round"
    />
  </svg>
);

export const ResetIcon: React.FC<PreferenceIconProps> = ({
  size = 14,
  className,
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
      d="M3.25 6.25H6.5V3M3.6 6.25A4.75 4.75 0 1 1 3.7 10.2"
      stroke="currentColor"
      strokeWidth="1.45"
      strokeLinecap="round"
      strokeLinejoin="round"
    />
  </svg>
);
