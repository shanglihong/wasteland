import React from 'react';
import type { QuickLinkItem } from '@/shared/config';
import { SiteBadgeIcon } from '@/shared/ui';

export interface SiteIconProps {
  site: Pick<QuickLinkItem, 'id' | 'name' | 'url'>;
  size?: number;
}

export const SiteIcon: React.FC<SiteIconProps> = ({ site, size = 16 }) => {
  switch (site.id) {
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
            d="M8 4.8l2.2 2.4M16 4.8l-2.2 2.4"
            stroke="#FF85A2"
            strokeWidth="1.8"
            strokeLinecap="round"
          />
          <rect
            x="3.5"
            y="7.2"
            width="17"
            height="12"
            rx="3.4"
            fill="rgba(255, 133, 162, 0.16)"
            stroke="#FF85A2"
            strokeWidth="1.8"
          />
          <path
            d="M9.4 12.2v2M14.6 12.2v2"
            stroke="#FF85A2"
            strokeWidth="1.9"
            strokeLinecap="round"
          />
        </svg>
      );
    case 'yhdm':
      return (
        <svg
          width={size}
          height={size}
          viewBox="0 0 24 24"
          fill="none"
          aria-hidden="true"
        >
          <g
            fill="rgba(253, 164, 175, 0.16)"
            stroke="#FDA4AF"
            strokeWidth="1.65"
            strokeLinejoin="round"
          >
            <path d="M12 3.2c1.7 1.5 2.4 4.1 1.1 6.2L12 10.9l-1.1-1.5C9.6 7.3 10.3 4.7 12 3.2Z" />
            <path
              d="M12 3.2c1.7 1.5 2.4 4.1 1.1 6.2L12 10.9l-1.1-1.5C9.6 7.3 10.3 4.7 12 3.2Z"
              transform="rotate(72 12 12)"
            />
            <path
              d="M12 3.2c1.7 1.5 2.4 4.1 1.1 6.2L12 10.9l-1.1-1.5C9.6 7.3 10.3 4.7 12 3.2Z"
              transform="rotate(144 12 12)"
            />
            <path
              d="M12 3.2c1.7 1.5 2.4 4.1 1.1 6.2L12 10.9l-1.1-1.5C9.6 7.3 10.3 4.7 12 3.2Z"
              transform="rotate(216 12 12)"
            />
            <path
              d="M12 3.2c1.7 1.5 2.4 4.1 1.1 6.2L12 10.9l-1.1-1.5C9.6 7.3 10.3 4.7 12 3.2Z"
              transform="rotate(288 12 12)"
            />
          </g>
          <circle cx="12" cy="12" r="1.5" fill="#FDA4AF" />
        </svg>
      );
    case 'weread':
      return (
        <svg
          width={size}
          height={size}
          viewBox="0 0 24 24"
          fill="none"
          aria-hidden="true"
        >
          <path
            d="M4 6.5c2.6 0 5.4.7 8 2.2 2.6-1.5 5.4-2.2 8-2.2v11.2c-2.6 0-5.4.7-8 2.1-2.6-1.4-5.4-2.1-8-2.1V6.5Z"
            fill="rgba(125, 211, 252, 0.16)"
            stroke="#7DD3FC"
            strokeWidth="1.8"
            strokeLinejoin="round"
          />
          <path
            d="M12 8.7v11"
            stroke="#7DD3FC"
            strokeWidth="1.7"
            strokeLinecap="round"
          />
        </svg>
      );
    default:
      return <SiteBadgeIcon name={site.name} url={site.url} size={size} />;
  }
};
