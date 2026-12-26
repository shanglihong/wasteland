import React from 'react';

export interface MindmapIconProps {
  className?: string;
}

export const AddChildNodeIcon: React.FC<MindmapIconProps> = ({ className }) => (
  <svg
    className={className}
    viewBox="0 0 24 24"
    fill="none"
    aria-hidden="true"
  >
    <rect
      x="3.5"
      y="5"
      width="6.5"
      height="5"
      rx="1.5"
      stroke="currentColor"
      strokeWidth="1.65"
    />
    <path
      d="M6.75 10V15.5C6.75 16.33 7.42 17 8.25 17H11.5"
      stroke="currentColor"
      strokeWidth="1.65"
      strokeLinecap="round"
      strokeLinejoin="round"
    />
    <rect
      x="11.5"
      y="14"
      width="9"
      height="5.5"
      rx="1.5"
      stroke="currentColor"
      strokeWidth="1.65"
    />
    <path
      d="M17 5.5V10.5M14.5 8H19.5"
      stroke="currentColor"
      strokeWidth="1.65"
      strokeLinecap="round"
    />
  </svg>
);

export const AddSiblingNodeIcon: React.FC<MindmapIconProps> = ({
  className,
}) => (
  <svg
    className={className}
    viewBox="0 0 24 24"
    fill="none"
    aria-hidden="true"
  >
    <path
      d="M5 4.5V19.5M5 8H8.5M5 16H8.5"
      stroke="currentColor"
      strokeWidth="1.65"
      strokeLinecap="round"
    />
    <rect
      x="8.5"
      y="5.25"
      width="11.5"
      height="5.5"
      rx="1.5"
      stroke="currentColor"
      strokeWidth="1.65"
    />
    <rect
      x="8.5"
      y="13.25"
      width="11.5"
      height="5.5"
      rx="1.5"
      stroke="currentColor"
      strokeWidth="1.65"
    />
  </svg>
);

export const MindmapLayoutIcon: React.FC<
  MindmapIconProps & { isSide: boolean }
> = ({ className, isSide }) => (
  <svg
    className={className}
    viewBox="0 0 24 24"
    fill="none"
    aria-hidden="true"
  >
    {isSide ? (
      <>
        <rect
          x="9.5"
          y="9.5"
          width="5"
          height="5"
          rx="1.3"
          stroke="currentColor"
          strokeWidth="1.65"
        />
        <path
          d="M9.5 12H6.5C5.67 12 5 11.33 5 10.5V7.5H3.5M6.5 12C5.67 12 5 12.67 5 13.5V16.5H3.5M14.5 12H17.5C18.33 12 19 11.33 19 10.5V7.5H20.5M17.5 12C18.33 12 19 12.67 19 13.5V16.5H20.5"
          stroke="currentColor"
          strokeWidth="1.65"
          strokeLinecap="round"
          strokeLinejoin="round"
        />
      </>
    ) : (
      <>
        <rect
          x="3.5"
          y="9.5"
          width="5.5"
          height="5"
          rx="1.3"
          stroke="currentColor"
          strokeWidth="1.65"
        />
        <path
          d="M9 12H13M13 12V7.2C13 6.54 13.54 6 14.2 6H20M13 12V16.8C13 17.46 13.54 18 14.2 18H20M13 12H20"
          stroke="currentColor"
          strokeWidth="1.65"
          strokeLinecap="round"
          strokeLinejoin="round"
        />
      </>
    )}
  </svg>
);

export const NodeStyleIcon: React.FC<MindmapIconProps> = ({ className }) => (
  <svg
    className={className}
    viewBox="0 0 24 24"
    fill="none"
    aria-hidden="true"
  >
    <path
      d="M12 4C7.58 4 4 7.36 4 11.5C4 15.64 7.58 19 12 19H13.4C14.5 19 15.3 18.1 15.1 17C14.95 16.2 15.55 15.4 16.35 15.4H17.5C19.43 15.4 20.5 13.85 20.5 11.8C20.5 7.45 16.7 4 12 4Z"
      stroke="currentColor"
      strokeWidth="1.65"
      strokeLinejoin="round"
    />
    <circle cx="8.5" cy="10.5" r="1" fill="currentColor" />
    <circle cx="11.8" cy="8.2" r="1" fill="currentColor" />
    <circle cx="15.5" cy="10" r="1" fill="currentColor" />
  </svg>
);

export const AttachNoteIcon: React.FC<MindmapIconProps> = ({ className }) => (
  <svg
    className={className}
    viewBox="0 0 24 24"
    fill="none"
    aria-hidden="true"
  >
    <path
      d="M15.8 7.6L9.4 14C8.46 14.94 8.46 16.46 9.4 17.4C10.34 18.34 11.86 18.34 12.8 17.4L19.1 11.1C20.87 9.33 20.87 6.47 19.1 4.7C17.33 2.93 14.47 2.93 12.7 4.7L6.2 11.2C3.6 13.8 3.6 18 6.2 20.6"
      stroke="currentColor"
      strokeWidth="1.65"
      strokeLinecap="round"
      strokeLinejoin="round"
    />
  </svg>
);
