import React from 'react';
import type { WeatherCondition } from '../model/types';

interface WeatherIconProps {
  condition: WeatherCondition;
  size?: number;
}

export const WeatherIcon: React.FC<WeatherIconProps> = ({
  condition,
  size = 18,
}) => {
  switch (condition) {
    case 'clear-day':
      return (
        <svg
          width={size}
          height={size}
          viewBox="0 0 24 24"
          fill="none"
          aria-hidden="true"
        >
          <circle cx="12" cy="12" r="5" fill="#FBBF24" />
          <g fill="#FDE047">
            <rect x="11.1" y="2.2" width="1.8" height="3.2" rx="0.9" />
            <rect x="11.1" y="18.6" width="1.8" height="3.2" rx="0.9" />
            <rect x="2.2" y="11.1" width="3.2" height="1.8" rx="0.9" />
            <rect x="18.6" y="11.1" width="3.2" height="1.8" rx="0.9" />
            <rect
              x="11.1"
              y="2.2"
              width="1.8"
              height="3.2"
              rx="0.9"
              transform="rotate(45 12 12)"
            />
            <rect
              x="11.1"
              y="18.6"
              width="1.8"
              height="3.2"
              rx="0.9"
              transform="rotate(45 12 12)"
            />
            <rect
              x="11.1"
              y="2.2"
              width="1.8"
              height="3.2"
              rx="0.9"
              transform="rotate(-45 12 12)"
            />
            <rect
              x="11.1"
              y="18.6"
              width="1.8"
              height="3.2"
              rx="0.9"
              transform="rotate(-45 12 12)"
            />
          </g>
        </svg>
      );
    case 'clear-night':
      return (
        <svg
          width={size}
          height={size}
          viewBox="0 0 24 24"
          fill="none"
          aria-hidden="true"
        >
          <path
            d="M19.2 14.5A7.2 7.2 0 0 1 9.5 4.8a7.6 7.6 0 1 0 9.7 9.7Z"
            fill="#FDE68A"
          />
          <circle cx="17.6" cy="6.6" r="1.2" fill="#BAE6FD" />
          <circle cx="15" cy="4.4" r="0.7" fill="#E0F2FE" />
        </svg>
      );
    case 'partly-cloudy-day':
      return (
        <svg
          width={size}
          height={size}
          viewBox="0 0 24 24"
          fill="none"
          aria-hidden="true"
        >
          <circle cx="15.8" cy="8.4" r="4.2" fill="#FBBF24" />
          <path
            d="M7 19.2h10.2a3.6 3.6 0 0 0 .5-7.16A5.2 5.2 0 0 0 7.7 10.7a4.3 4.3 0 0 0-.7 8.5Z"
            fill="#F1F5F9"
          />
        </svg>
      );
    case 'partly-cloudy-night':
      return (
        <svg
          width={size}
          height={size}
          viewBox="0 0 24 24"
          fill="none"
          aria-hidden="true"
        >
          <path
            d="M20.4 10.6a4.4 4.4 0 0 1-5.6-5.6 4.7 4.7 0 1 0 5.6 5.6Z"
            fill="#FDE68A"
          />
          <path
            d="M7 19.2h10.2a3.6 3.6 0 0 0 .5-7.16A5.2 5.2 0 0 0 7.7 10.7a4.3 4.3 0 0 0-.7 8.5Z"
            fill="#E2E8F0"
          />
        </svg>
      );
    case 'cloudy':
      return (
        <svg
          width={size}
          height={size}
          viewBox="0 0 24 24"
          fill="none"
          aria-hidden="true"
        >
          <path
            d="M9.6 15.2h8.2a3 3 0 0 0 .4-5.96A4.3 4.3 0 0 0 10 8.2a3.5 3.5 0 0 0-.4 7Z"
            fill="#94A3B8"
          />
          <path
            d="M6.6 18.6h9.6a3.5 3.5 0 0 0 .5-6.96A5 5 0 0 0 7.2 10.4a4.1 4.1 0 0 0-.6 8.2Z"
            fill="#E2E8F0"
          />
        </svg>
      );
    case 'fog':
      return (
        <svg
          width={size}
          height={size}
          viewBox="0 0 24 24"
          fill="none"
          aria-hidden="true"
        >
          <path
            d="M6.6 14.4h10.6a3.2 3.2 0 0 0 .4-6.38A4.7 4.7 0 0 0 8.2 7a3.7 3.7 0 0 0-1.6 7.4Z"
            fill="#CBD5E1"
          />
          <rect x="4.8" y="16.4" width="14.4" height="1.9" rx="0.95" fill="#94A3B8" />
          <rect x="7" y="19.5" width="10" height="1.9" rx="0.95" fill="#64748B" />
        </svg>
      );
    case 'rain':
      return (
        <svg
          width={size}
          height={size}
          viewBox="0 0 24 24"
          fill="none"
          aria-hidden="true"
        >
          <path
            d="M6.8 14.8h10.2a3.3 3.3 0 0 0 .5-6.56A4.8 4.8 0 0 0 8 7.1a3.9 3.9 0 0 0-1.2 7.7Z"
            fill="#E2E8F0"
          />
          <g fill="#38BDF8">
            <rect
              x="7.6"
              y="16.6"
              width="2"
              height="4.4"
              rx="1"
              transform="rotate(18 8.6 18.8)"
            />
            <rect
              x="11.4"
              y="16.8"
              width="2"
              height="4.4"
              rx="1"
              transform="rotate(18 12.4 19)"
            />
            <rect
              x="15.2"
              y="16.6"
              width="2"
              height="4.4"
              rx="1"
              transform="rotate(18 16.2 18.8)"
            />
          </g>
        </svg>
      );
    case 'thunderstorm':
      return (
        <svg
          width={size}
          height={size}
          viewBox="0 0 24 24"
          fill="none"
          aria-hidden="true"
        >
          <path
            d="M6.8 14.6h10.2a3.3 3.3 0 0 0 .5-6.56A4.8 4.8 0 0 0 8 6.9a3.9 3.9 0 0 0-1.2 7.7Z"
            fill="#CBD5E1"
          />
          <path
            d="M13 13.6h-2.5l-1.4 4.1h2.1l-.9 3.6 4.1-5.1h-2.2l.8-2.6Z"
            fill="#FACC15"
          />
        </svg>
      );
    case 'snow':
      return (
        <svg
          width={size}
          height={size}
          viewBox="0 0 24 24"
          fill="none"
          aria-hidden="true"
        >
          <path
            d="M6.8 14.8h10.2a3.3 3.3 0 0 0 .5-6.56A4.8 4.8 0 0 0 8 7.1a3.9 3.9 0 0 0-1.2 7.7Z"
            fill="#E2E8F0"
          />
          <circle cx="8.6" cy="18.2" r="1.4" fill="#7DD3FC" />
          <circle cx="12.2" cy="19.6" r="1.4" fill="#E0F2FE" />
          <circle cx="15.8" cy="18.2" r="1.4" fill="#7DD3FC" />
        </svg>
      );
  }
};
