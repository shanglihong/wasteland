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
          stroke="currentColor"
          strokeWidth="1.65"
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
        d="M4.5 6.2C4.5 5.26 5.26 4.5 6.2 4.5H11C12.1 4.5 13 5.4 13 6.5V19.5C13 18.67 12.33 18 11.5 18H6.2C5.26 18 4.5 17.24 4.5 16.3V6.2Z"
        stroke="currentColor"
        strokeWidth="1.65"
        strokeLinejoin="round"
      />
      <path
        d="M19.5 6.2C19.5 5.26 18.74 4.5 17.8 4.5H13C11.9 4.5 11 5.4 11 6.5V19.5C11 18.67 11.67 18 12.5 18H17.8C18.74 18 19.5 17.24 19.5 16.3V6.2Z"
        stroke="currentColor"
        strokeWidth="1.65"
        strokeLinejoin="round"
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
        <rect
          x="7"
          y="7"
          width="10"
          height="10"
          rx="2"
          stroke="currentColor"
          strokeWidth="1.7"
        />
        <path
          d="M9.5 3.5V7M14.5 3.5V7M9.5 17V20.5M14.5 17V20.5M3.5 9.5H7M3.5 14.5H7M17 9.5H20.5M17 14.5H20.5"
          stroke="currentColor"
          strokeWidth="1.65"
          strokeLinecap="round"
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
        <path
          d="M8.5 8L4 12L8.5 16M15.5 8L20 12L15.5 16M13.5 5.5L10.5 18.5"
          stroke="currentColor"
          strokeWidth="1.7"
          strokeLinecap="round"
          strokeLinejoin="round"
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
      <circle cx="12" cy="12" r="8.5" stroke="currentColor" strokeWidth="1.65" />
      <path
        d="M3.8 12H20.2M12 3.5C14.3 5.9 15.5 8.8 15.5 12C15.5 15.2 14.3 18.1 12 20.5C9.7 18.1 8.5 15.2 8.5 12C8.5 8.8 9.7 5.9 12 3.5Z"
        stroke="currentColor"
        strokeWidth="1.55"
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
          d="M4 16.5L9.5 11L13.5 14.5L20 7.5M20 7.5H15.2M20 7.5V12.2"
          stroke="currentColor"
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
          cx="11"
          cy="11"
          r="6.5"
          stroke="currentColor"
          strokeWidth="1.7"
        />
        <path
          d="M16 16L20 20"
          stroke="currentColor"
          strokeWidth="1.7"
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
        d="M12 3.8L13.9 9.1L19.2 11L13.9 12.9L12 18.2L10.1 12.9L4.8 11L10.1 9.1L12 3.8Z"
        stroke="currentColor"
        strokeWidth="1.65"
        strokeLinejoin="round"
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
