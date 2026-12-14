import React from 'react';
import type { HotTopicCategoryId } from '@/entities/hot-topics';
import type { ReadingRankCategoryId } from '@/entities/reading-rank';
import type { InfoSectionId } from '../config/sections';

export const SectionIcon: React.FC<{ sectionId: InfoSectionId }> = ({
  sectionId,
}) => {
  if (sectionId === 'hot-topics') {
    return (
      <svg
        className="info-drawer-section-icon"
        width="15"
        height="15"
        viewBox="0 0 24 24"
        fill="none"
        aria-hidden="true"
      >
        <path
          d="M12.3 3.6C13.5 6.1 11.4 8.1 10.6 9.6C9.8 11.2 10.6 12.8 11.8 13.5C11.9 12 13.1 10.9 14.2 10.1C16.6 11.7 17.8 14 17.4 16.5C17 19.1 14.8 20.8 12 20.8C8.8 20.8 6.4 18.4 6.6 15.1C6.8 11.4 9.6 7.5 12.3 3.6Z"
          fill="rgba(251, 113, 133, 0.22)"
          stroke="#FB7185"
          strokeWidth="1.7"
          strokeLinecap="round"
          strokeLinejoin="round"
        />
        <path
          d="M12.1 13.2C13.5 14.3 14.2 15.6 14 17C13.8 18.2 13 19 11.8 19C10.5 19 9.7 18.1 9.8 16.8C9.9 15.3 10.9 14.1 12.1 13.2Z"
          fill="rgba(251, 191, 36, 0.3)"
          stroke="#FBBF24"
          strokeWidth="1.35"
          strokeLinecap="round"
          strokeLinejoin="round"
        />
      </svg>
    );
  }

  return (
    <svg
      className="info-drawer-section-icon"
      width="15"
      height="15"
      viewBox="0 0 24 24"
      fill="none"
      aria-hidden="true"
    >
      <path
        d="M4.8 5H9A3 3 0 0 1 12 8A3 3 0 0 1 15 5H19.2A1.3 1.3 0 0 1 20.5 6.3V16.3A1.3 1.3 0 0 1 19.2 17.6H14.2A2.2 2.2 0 0 0 12 19.8A2.2 2.2 0 0 0 9.8 17.6H4.8A1.3 1.3 0 0 1 3.5 16.3V6.3A1.3 1.3 0 0 1 4.8 5Z"
        fill="rgba(125, 211, 252, 0.2)"
        stroke="#7DD3FC"
        strokeWidth="1.7"
        strokeLinecap="round"
        strokeLinejoin="round"
      />
      <path
        d="M12 8V19.8"
        stroke="#38BDF8"
        strokeWidth="1.65"
        strokeLinecap="round"
      />
      <path
        d="M6.6 9.5H9.4M6.6 12.8H9.2M14.6 9.5H17.4M14.8 12.8H17.4"
        stroke="#38BDF8"
        strokeWidth="1.3"
        strokeLinecap="round"
        strokeOpacity="0.82"
      />
    </svg>
  );
};

export const HotCategoryIcon: React.FC<{ categoryId: HotTopicCategoryId }> = ({
  categoryId,
}) => {
  if (categoryId === 'tech') {
    return (
      <svg
        className="info-board-subtab-icon"
        width="13"
        height="13"
        viewBox="0 0 24 24"
        fill="none"
        aria-hidden="true"
      >
        <path
          d="M9.5 3.5V7M14.5 3.5V7M9.5 17V20.5M14.5 17V20.5M3.5 9.5H7M3.5 14.5H7M17 9.5H20.5M17 14.5H20.5"
          stroke="#C4B5FD"
          strokeWidth="1.6"
          strokeLinecap="round"
        />
        <rect
          x="7"
          y="7"
          width="10"
          height="10"
          rx="2"
          fill="rgba(167, 139, 250, 0.22)"
          stroke="#A78BFA"
          strokeWidth="1.7"
        />
        <rect
          x="10.2"
          y="10.2"
          width="3.6"
          height="3.6"
          rx="0.8"
          fill="#C4B5FD"
          fillOpacity="0.88"
        />
      </svg>
    );
  }

  if (categoryId === 'dev') {
    return (
      <svg
        className="info-board-subtab-icon"
        width="13"
        height="13"
        viewBox="0 0 24 24"
        fill="none"
        aria-hidden="true"
      >
        <rect
          x="2.8"
          y="4.8"
          width="18.4"
          height="14.4"
          rx="3.5"
          fill="rgba(52, 211, 153, 0.14)"
        />
        <path
          d="M8.5 8L4.2 12L8.5 16M15.5 8L19.8 12L15.5 16"
          stroke="#34D399"
          strokeWidth="1.75"
          strokeLinecap="round"
          strokeLinejoin="round"
        />
        <path
          d="M13.4 6.2L10.6 17.8"
          stroke="#6EE7B7"
          strokeWidth="1.65"
          strokeLinecap="round"
        />
      </svg>
    );
  }

  return (
    <svg
      className="info-board-subtab-icon"
      width="13"
      height="13"
      viewBox="0 0 24 24"
      fill="none"
      aria-hidden="true"
    >
      <circle
        cx="12"
        cy="12"
        r="8.5"
        fill="rgba(56, 189, 248, 0.18)"
        stroke="#38BDF8"
        strokeWidth="1.65"
      />
      <path
        d="M3.8 12H20.2M12 3.5C14.3 5.9 15.5 8.8 15.5 12C15.5 15.2 14.3 18.1 12 20.5C9.7 18.1 8.5 15.2 8.5 12C8.5 8.8 9.7 5.9 12 3.5Z"
        stroke="#7DD3FC"
        strokeWidth="1.45"
      />
    </svg>
  );
};

export const ReadingCategoryIcon: React.FC<{
  categoryId: ReadingRankCategoryId;
}> = ({ categoryId }) => {
  if (categoryId === 'rising') {
    return (
      <svg
        className="info-board-subtab-icon"
        width="13"
        height="13"
        viewBox="0 0 24 24"
        fill="none"
        aria-hidden="true"
      >
        <path
          d="M4 16.5L9.5 11L13.5 14.5L20 7.5V19H4V16.5Z"
          fill="rgba(251, 191, 36, 0.16)"
        />
        <path
          d="M4 16.5L9.5 11L13.5 14.5L20 7.5"
          stroke="#FBBF24"
          strokeWidth="1.75"
          strokeLinecap="round"
          strokeLinejoin="round"
        />
        <path
          d="M15.2 7.5H20V12.2"
          stroke="#FDE68A"
          strokeWidth="1.75"
          strokeLinecap="round"
          strokeLinejoin="round"
        />
      </svg>
    );
  }

  if (categoryId === 'hot-search') {
    return (
      <svg
        className="info-board-subtab-icon"
        width="13"
        height="13"
        viewBox="0 0 24 24"
        fill="none"
        aria-hidden="true"
      >
        <circle
          cx="10.8"
          cy="10.8"
          r="6.3"
          fill="rgba(251, 113, 133, 0.2)"
          stroke="#FB7185"
          strokeWidth="1.7"
        />
        <path
          d="M8.3 8.5A3.6 3.6 0 0 1 11.4 7.3"
          stroke="#FDA4AF"
          strokeWidth="1.45"
          strokeLinecap="round"
        />
        <path
          d="M15.6 15.6L20 20"
          stroke="#FDA4AF"
          strokeWidth="1.85"
          strokeLinecap="round"
        />
      </svg>
    );
  }

  return (
    <svg
      className="info-board-subtab-icon"
      width="13"
      height="13"
      viewBox="0 0 24 24"
      fill="none"
      aria-hidden="true"
    >
      <path
        d="M11 4.2L12.8 9.2L17.8 11L12.8 12.8L11 17.8L9.2 12.8L4.2 11L9.2 9.2L11 4.2Z"
        fill="rgba(125, 211, 252, 0.22)"
        stroke="#7DD3FC"
        strokeWidth="1.65"
        strokeLinejoin="round"
      />
      <path
        d="M18.4 4.2L19 5.8L20.6 6.4L19 7L18.4 8.6L17.8 7L16.2 6.4L17.8 5.8L18.4 4.2Z"
        fill="#FDE68A"
      />
    </svg>
  );
};

export const ClockMiniIcon: React.FC = () => (
  <svg
    className="info-board-meta-icon"
    width="12"
    height="12"
    viewBox="0 0 24 24"
    fill="none"
    aria-hidden="true"
  >
    <circle cx="12" cy="12" r="8.5" stroke="currentColor" strokeWidth="1.7" />
    <path
      d="M12 7.5V12.2L15 14"
      stroke="currentColor"
      strokeWidth="1.7"
      strokeLinecap="round"
      strokeLinejoin="round"
    />
  </svg>
);

export const TrendUpMiniIcon: React.FC = () => (
  <svg
    className="info-board-signal-icon"
    width="11"
    height="11"
    viewBox="0 0 12 12"
    fill="none"
    aria-hidden="true"
  >
    <path
      d="M6 9.5V2.5M6 2.5L3 5.5M6 2.5L9 5.5"
      stroke="currentColor"
      strokeWidth="1.5"
      strokeLinecap="round"
      strokeLinejoin="round"
    />
  </svg>
);

export const ExternalMiniIcon: React.FC = () => (
  <svg
    className="info-board-item-external"
    width="12"
    height="12"
    viewBox="0 0 16 16"
    fill="none"
    aria-hidden="true"
  >
    <path
      d="M5.5 10.5L11 5M11 5H6.5M11 5V9.5"
      stroke="currentColor"
      strokeWidth="1.5"
      strokeLinecap="round"
      strokeLinejoin="round"
    />
  </svg>
);
