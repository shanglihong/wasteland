import React from 'react';
import type { DeviceType } from '../model/types';

export interface DeviceTypeIconProps {
  type: DeviceType;
  className?: string;
}

export const DeviceTypeIcon: React.FC<DeviceTypeIconProps> = ({
  type,
  className,
}) => {
  if (type === 'mobile') {
    return (
      <svg
        className={className}
        width="18"
        height="18"
        viewBox="0 0 24 24"
        fill="none"
        aria-hidden="true"
      >
        <rect
          x="6.5"
          y="2.8"
          width="11"
          height="18.4"
          rx="2.2"
          stroke="currentColor"
          strokeWidth="1.6"
        />
        <path
          d="M10.5 18H13.5"
          stroke="currentColor"
          strokeWidth="1.6"
          strokeLinecap="round"
        />
      </svg>
    );
  }

  if (type === 'tablet') {
    return (
      <svg
        className={className}
        width="18"
        height="18"
        viewBox="0 0 24 24"
        fill="none"
        aria-hidden="true"
      >
        <rect
          x="4.2"
          y="3.5"
          width="15.6"
          height="17"
          rx="2.2"
          stroke="currentColor"
          strokeWidth="1.6"
        />
        <circle cx="12" cy="17.6" r="0.9" fill="currentColor" />
      </svg>
    );
  }

  return (
    <svg
      className={className}
      width="18"
      height="18"
      viewBox="0 0 24 24"
      fill="none"
      aria-hidden="true"
    >
      <rect
        x="3"
        y="4.2"
        width="18"
        height="12.4"
        rx="2"
        stroke="currentColor"
        strokeWidth="1.6"
      />
      <path
        d="M8.5 20H15.5M12 16.6V20"
        stroke="currentColor"
        strokeWidth="1.6"
        strokeLinecap="round"
      />
    </svg>
  );
};
