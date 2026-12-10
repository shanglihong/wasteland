import React from 'react';
import type { AuthProvider } from '@/shared/config';

export interface QrProviderIconProps {
  provider: AuthProvider;
  size?: number;
  className?: string;
}

export const QrProviderIcon: React.FC<QrProviderIconProps> = ({
  provider,
  size = 18,
  className,
}) => {
  if (provider === 'feishu') {
    return (
      <svg
        width={size}
        height={size}
        viewBox="0 0 24 24"
        fill="none"
        className={className}
        aria-hidden="true"
      >
        <path
          d="M5.4 4.6L18.8 11.8L10.8 16.2L5.4 4.6Z"
          fill="rgba(56, 189, 248, 0.16)"
          stroke="#38BDF8"
          strokeWidth="1.65"
          strokeLinejoin="round"
        />
        <path
          d="M5.4 4.6L10.8 16.2L7.1 19.3C6.4 19.9 5.4 19.4 5.4 18.5V4.6Z"
          fill="rgba(56, 189, 248, 0.28)"
          stroke="#38BDF8"
          strokeWidth="1.65"
          strokeLinejoin="round"
        />
        <path
          d="M8.5 11.3L18.8 11.8"
          stroke="#7DD3FC"
          strokeWidth="1.45"
          strokeLinecap="round"
        />
      </svg>
    );
  }

  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 24 24"
      fill="none"
      className={className}
      aria-hidden="true"
    >
      <path
        d="M10.35 15.82C9.9 15.85 9.5 15.84 9.1 15.8L6.2 17.2L6.9 15C4.6 13.9 3.2 12 3.2 9.9C3.2 6.8 6.2 4.4 9.8 4.4C13.3 4.4 16 6.8 16.2 10.05A5.4 4.3 0 0 0 10.35 15.82Z"
        fill="rgba(52, 211, 153, 0.14)"
      />
      <path
        d="M10.35 15.82C9.9 15.85 9.5 15.84 9.1 15.8L6.2 17.2L6.9 15C4.6 13.9 3.2 12 3.2 9.9C3.2 6.8 6.2 4.4 9.8 4.4C13.3 4.4 16 6.8 16.2 10.05"
        stroke="#34D399"
        strokeWidth="1.65"
        strokeLinecap="round"
        strokeLinejoin="round"
      />
      <path
        d="M15.4 10C12.4 10 10 11.9 10 14.3C10 16.7 12.4 18.6 15.4 18.6C16 18.6 16.6 18.5 17.2 18.3L19.4 19.5L18.9 17.4C20.1 16.6 20.8 15.5 20.8 14.3C20.8 11.9 18.4 10 15.4 10Z"
        fill="rgba(52, 211, 153, 0.22)"
        stroke="#34D399"
        strokeWidth="1.65"
        strokeLinejoin="round"
      />
      <circle cx="7.6" cy="9.2" r="0.85" fill="#6EE7B7" />
      <circle cx="11.6" cy="9.2" r="0.85" fill="#6EE7B7" />
      <circle cx="13.7" cy="14.1" r="0.8" fill="#6EE7B7" />
      <circle cx="17.1" cy="14.1" r="0.8" fill="#6EE7B7" />
    </svg>
  );
};
