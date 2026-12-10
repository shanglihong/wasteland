import React, { useId } from 'react';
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
  const uid = useId();

  if (provider === 'feishu') {
    const topGrad = `${uid}-feishu-top`;
    const bottomGrad = `${uid}-feishu-bottom`;
    return (
      <svg
        width={size}
        height={size}
        viewBox="0 0 24 24"
        fill="none"
        className={className}
        aria-hidden="true"
      >
        <defs>
          <linearGradient
            id={topGrad}
            x1="4"
            y1="4"
            x2="18"
            y2="14"
            gradientUnits="userSpaceOnUse"
          >
            <stop offset="0%" stopColor="#00D6B9" />
            <stop offset="100%" stopColor="#3370FF" />
          </linearGradient>
          <linearGradient
            id={bottomGrad}
            x1="6"
            y1="11"
            x2="20"
            y2="20"
            gradientUnits="userSpaceOnUse"
          >
            <stop offset="0%" stopColor="#3370FF" />
            <stop offset="100%" stopColor="#1456F0" />
          </linearGradient>
        </defs>
        <path
          d="M5.2 4.4C5.5 3.8 6.3 3.7 6.9 4.1L19.6 11.4C20.1 11.7 20.1 12.4 19.6 12.7L12.7 16.5L5.2 4.4Z"
          fill={`url(#${topGrad})`}
        />
        <path
          d="M5.2 4.4L12.7 16.5L8.2 19.8C7.5 20.3 6.5 19.8 6.5 18.9V13.4L4.6 6.2C4.4 5.5 4.7 4.8 5.2 4.4Z"
          fill={`url(#${bottomGrad})`}
        />
        <path
          d="M10.4 11.6L19.6 11.4C20.1 11.7 20.1 12.4 19.6 12.7L12.7 16.5L10.4 11.6Z"
          fill="#00B8A9"
          fillOpacity="0.45"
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
        d="M9.6 4.5C5.6 4.5 2.5 7.2 2.5 10.6C2.5 12.5 3.5 14.2 5.1 15.3L4.4 17.6L6.9 16.4C7.8 16.6 8.7 16.8 9.6 16.8C9.9 16.8 10.2 16.8 10.5 16.7C10.2 16.1 10.1 15.4 10.1 14.7C10.1 11.7 12.9 9.3 16.3 9.3C16.5 9.3 16.7 9.3 16.9 9.3C16.2 6.5 13.2 4.5 9.6 4.5Z"
        fill="#2DC100"
      />
      <path
        d="M16.3 10.5C13.3 10.5 10.9 12.5 10.9 15C10.9 17.5 13.3 19.5 16.3 19.5C17 19.5 17.6 19.4 18.2 19.2L20.1 20.2L19.6 18.3C20.8 17.5 21.6 16.3 21.6 15C21.6 12.5 19.2 10.5 16.3 10.5Z"
        fill="#07C160"
      />
      <circle cx="7.3" cy="9.4" r="0.9" fill="#FFFFFF" />
      <circle cx="11.5" cy="9.4" r="0.9" fill="#FFFFFF" />
      <circle cx="14.5" cy="14.5" r="0.8" fill="#FFFFFF" />
      <circle cx="18.1" cy="14.5" r="0.8" fill="#FFFFFF" />
    </svg>
  );
};
