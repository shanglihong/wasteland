import React, { useId } from 'react';
import type { SearchEngine } from '@/shared/config';
import { SiteBadgeIcon } from '@/shared/ui';

export interface EngineIconProps {
  engine: Pick<SearchEngine, 'id' | 'name' | 'searchUrlTemplate'>;
  size?: number;
}

interface BaiduIconProps {
  size: number;
}

const BaiduIcon: React.FC<BaiduIconProps> = ({ size }) => {
  const gradientId = useId();

  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 24 24"
      fill="none"
      aria-hidden="true"
    >
      <defs>
        <linearGradient
          id={gradientId}
          x1="4"
          y1="3"
          x2="20"
          y2="21"
          gradientUnits="userSpaceOnUse"
        >
          <stop offset="0%" stopColor="#6B8EFF" />
          <stop offset="100%" stopColor="#4364F7" />
        </linearGradient>
      </defs>
      <ellipse
        cx="5.1"
        cy="10.8"
        rx="2.05"
        ry="2.85"
        transform="rotate(-18 5.1 10.8)"
        fill={`url(#${gradientId})`}
      />
      <ellipse
        cx="9.2"
        cy="6.3"
        rx="2.15"
        ry="3"
        transform="rotate(-7 9.2 6.3)"
        fill={`url(#${gradientId})`}
      />
      <ellipse
        cx="14.8"
        cy="6.4"
        rx="2.15"
        ry="3"
        transform="rotate(8 14.8 6.4)"
        fill={`url(#${gradientId})`}
      />
      <ellipse
        cx="18.9"
        cy="11"
        rx="2.05"
        ry="2.85"
        transform="rotate(19 18.9 11)"
        fill={`url(#${gradientId})`}
      />
      <path
        d="M12 10.7c-2.65 0-4.3 1.85-5.25 3.65-.9 1.7-1.1 3.7.35 4.8 1.25.95 2.9.65 4.1.4.55-.12 1.05-.12 1.6 0 1.2.25 2.85.55 4.1-.4 1.45-1.1 1.25-3.1.35-4.8-.95-1.8-2.6-3.65-5.25-3.65Z"
        fill={`url(#${gradientId})`}
      />
    </svg>
  );
};

export const EngineIcon: React.FC<EngineIconProps> = ({
  engine,
  size = 22,
}) => {
  switch (engine.id) {
    case 'baidu':
      return <BaiduIcon size={size} />;
    case 'bing':
      return (
        <svg
          width={size}
          height={size}
          viewBox="0 0 24 24"
          fill="none"
          aria-hidden="true"
        >
          <path
            d="M6.2 3.5l3.7 1.3v12.8l5.3-3.1-2.5-1.2-1.5-3.9 7.6 2.7v4.1L9.9 21l-3.7-2.1V3.5Z"
            fill="#2DD4BF"
          />
          <path
            d="M11.2 9.4l7.6 2.7v4.1l-3.6 2.1v-3.8l-2.5-1.2-1.5-3.9Z"
            fill="#5EEAD4"
          />
        </svg>
      );
    case 'google':
      return (
        <svg
          width={size}
          height={size}
          viewBox="0 0 24 24"
          fill="none"
          aria-hidden="true"
        >
          <path
            d="M17.3 6.7A7.5 7.5 0 0 0 5.4 8.5"
            stroke="#FF6B6B"
            strokeWidth="2.8"
            strokeLinecap="round"
          />
          <path
            d="M5.4 8.5A7.5 7.5 0 0 0 5.4 15.5"
            stroke="#FFD43B"
            strokeWidth="2.8"
            strokeLinecap="round"
          />
          <path
            d="M5.4 15.5A7.5 7.5 0 0 0 17.3 17.3"
            stroke="#51CF66"
            strokeWidth="2.8"
            strokeLinecap="round"
          />
          <path
            d="M12.2 12h7.3a7.5 7.5 0 0 1-2.2 5.3"
            stroke="#4DABF7"
            strokeWidth="2.8"
            strokeLinecap="round"
            strokeLinejoin="round"
          />
        </svg>
      );
    case 'github':
      return (
        <svg
          width={size}
          height={size}
          viewBox="0 0 24 24"
          fill="none"
          aria-hidden="true"
        >
          <path
            fillRule="evenodd"
            clipRule="evenodd"
            d="M12 2.5C6.75 2.5 2.5 6.84 2.5 12.2c0 4.28 2.73 7.91 6.5 9.2.48.09.65-.21.65-.46 0-.23-.01-.99-.01-1.79-2.64.59-3.2-1.15-3.2-1.15-.43-1.12-1.06-1.42-1.06-1.42-.86-.6.07-.59.07-.59.95.07 1.46 1 1.46 1 .85 1.48 2.22 1.05 2.76.8.09-.62.33-1.05.6-1.29-2.11-.24-4.33-1.08-4.33-4.8 0-1.06.37-1.93.98-2.61-.1-.25-.43-1.24.09-2.58 0 0 .8-.26 2.62 1a8.88 8.88 0 0 1 4.76 0c1.82-1.26 2.62-1 2.62-1 .52 1.34.19 2.33.09 2.58.61.68.98 1.55.98 2.61 0 3.73-2.22 4.55-4.34 4.79.34.3.65.89.65 1.8 0 1.3-.01 2.35-.01 2.67 0 .26.17.56.66.46 3.77-1.29 6.49-4.92 6.49-9.2 0-5.36-4.25-9.7-9.5-9.7Z"
            fill="#F8FAFC"
          />
        </svg>
      );
    case 'zhihu':
      return (
        <svg
          width={size}
          height={size}
          viewBox="0 0 24 24"
          fill="none"
          aria-hidden="true"
        >
          <rect x="3" y="3" width="18" height="18" rx="5" fill="#38BDF8" />
          <path
            d="M8.2 8.4h7.6l-7.6 7.2h7.6"
            stroke="#0F172A"
            strokeWidth="2.2"
            strokeLinecap="round"
            strokeLinejoin="round"
          />
        </svg>
      );
    case 'bilibili':
      return (
        <svg
          width={size}
          height={size}
          viewBox="0 0 24 24"
          fill="none"
          aria-hidden="true"
        >
          <path
            d="M7.8 4.4l2.3 2.4M16.2 4.4l-2.3 2.4"
            stroke="#FF7597"
            strokeWidth="2"
            strokeLinecap="round"
          />
          <rect
            x="3.5"
            y="7"
            width="17"
            height="12.4"
            rx="3.6"
            fill="rgba(255, 117, 151, 0.22)"
            stroke="#FF7597"
            strokeWidth="2"
          />
          <path
            d="M9.2 12v2.4M14.8 12v2.4"
            stroke="#FF7597"
            strokeWidth="2.2"
            strokeLinecap="round"
          />
        </svg>
      );
    default:
      return (
        <SiteBadgeIcon
          name={engine.name}
          url={engine.searchUrlTemplate}
          size={size}
        />
      );
  }
};
