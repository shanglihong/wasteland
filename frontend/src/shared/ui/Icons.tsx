import React, { useId } from 'react';

export interface IconProps {
  size?: number;
  className?: string;
  strokeWidth?: number;
}

export interface PomodoroIconProps extends IconProps {
  /** 专注进度（0~1）。省略时渲染静态番茄图标；传入后自下而上按进度填充果身颜色。 */
  progress?: number;
  /** 暂停状态，适度降低填充饱和度以区分运行态 */
  paused?: boolean;
}

export const CloseIcon: React.FC<IconProps> = ({
  size = 14,
  className,
  strokeWidth = 1.6,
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
      d="M4.25 4.25L11.75 11.75M11.75 4.25L4.25 11.75"
      stroke="currentColor"
      strokeWidth={strokeWidth}
      strokeLinecap="round"
    />
  </svg>
);

export const ExternalLinkIcon: React.FC<IconProps> = ({
  size = 12,
  className,
  strokeWidth = 1.5,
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
      d="M5.5 10.5L11 5M11 5H6.5M11 5V9.5"
      stroke="currentColor"
      strokeWidth={strokeWidth}
      strokeLinecap="round"
      strokeLinejoin="round"
    />
  </svg>
);

export const ChevronLeftIcon: React.FC<IconProps> = ({
  size = 16,
  className,
  strokeWidth = 1.65,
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
      d="M10 3.5L5.5 8L10 12.5"
      stroke="currentColor"
      strokeWidth={strokeWidth}
      strokeLinecap="round"
      strokeLinejoin="round"
    />
  </svg>
);

export const SearchIcon: React.FC<IconProps> = ({
  size = 16,
  className,
  strokeWidth = 1.7,
}) => (
  <svg
    className={className}
    width={size}
    height={size}
    viewBox="0 0 24 24"
    fill="none"
    aria-hidden="true"
  >
    <circle
      cx="11"
      cy="11"
      r="6.8"
      stroke="currentColor"
      strokeWidth={strokeWidth}
    />
    <path
      d="M16.2 16.2L20 20"
      stroke="currentColor"
      strokeWidth={strokeWidth}
      strokeLinecap="round"
    />
  </svg>
);

export const PlusIcon: React.FC<IconProps> = ({
  size = 16,
  className,
  strokeWidth = 1.6,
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
      d="M8 3.2V12.8M3.2 8H12.8"
      stroke="currentColor"
      strokeWidth={strokeWidth}
      strokeLinecap="round"
    />
  </svg>
);

export const CheckIcon: React.FC<IconProps> = ({
  size = 16,
  className,
  strokeWidth = 1.7,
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
      d="M3.5 8.4L6.6 11.4L12.6 5"
      stroke="currentColor"
      strokeWidth={strokeWidth}
      strokeLinecap="round"
      strokeLinejoin="round"
    />
  </svg>
);

export const TrashIcon: React.FC<IconProps> = ({
  size = 16,
  className,
  strokeWidth = 1.45,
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
      d="M2.8 4.5H13.2M6 4.5V3.3A1 1 0 0 1 7 2.3h2a1 1 0 0 1 1 1v1.2M4.3 4.5L4.9 12.4A1.3 1.3 0 0 0 6.2 13.6h3.6a1.3 1.3 0 0 0 1.3-1.2l.6-7.9"
      stroke="currentColor"
      strokeWidth={strokeWidth}
      strokeLinecap="round"
      strokeLinejoin="round"
    />
  </svg>
);

export const EditIcon: React.FC<IconProps> = ({
  size = 16,
  className,
  strokeWidth = 1.45,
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
      d="M11.2 2.8L13.2 4.8L5.6 12.4L3 13L3.6 10.4L11.2 2.8Z"
      stroke="currentColor"
      strokeWidth={strokeWidth}
      strokeLinecap="round"
      strokeLinejoin="round"
    />
  </svg>
);

export const TagIcon: React.FC<IconProps> = ({
  size = 16,
  className,
  strokeWidth = 1.5,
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
      d="M2.8 8.3V3.8A1 1 0 0 1 3.8 2.8H8.3L13.2 7.7A1.2 1.2 0 0 1 13.2 9.4L9.4 13.2A1.2 1.2 0 0 1 7.7 13.2L2.8 8.3Z"
      stroke="currentColor"
      strokeWidth={strokeWidth}
      strokeLinecap="round"
      strokeLinejoin="round"
    />
    <circle cx="5.8" cy="5.8" r="0.8" fill="currentColor" />
  </svg>
);

export const MoreVerticalIcon: React.FC<IconProps> = ({
  size = 16,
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
    <circle cx="8" cy="3.5" r="1.2" fill="currentColor" />
    <circle cx="8" cy="8" r="1.2" fill="currentColor" />
    <circle cx="8" cy="12.5" r="1.2" fill="currentColor" />
  </svg>
);

export const MindMapIcon: React.FC<IconProps> = ({
  size = 14,
  className,
  strokeWidth = 1.6,
}) => (
  <svg
    className={className}
    width={size}
    height={size}
    viewBox="0 0 24 24"
    fill="none"
    aria-hidden="true"
  >
    <circle cx="5" cy="12" r="2.1" stroke="currentColor" strokeWidth={strokeWidth} />
    <circle cx="19" cy="6" r="2.1" stroke="currentColor" strokeWidth={strokeWidth} />
    <circle cx="19" cy="18" r="2.1" stroke="currentColor" strokeWidth={strokeWidth} />
    <path
      d="M7.1 12H12C13.5 12 13.5 6 16.9 6M12 12C13.5 12 13.5 18 16.9 18"
      stroke="currentColor"
      strokeWidth={strokeWidth}
    />
  </svg>
);

export const FolderIcon: React.FC<IconProps> = ({
  size = 13,
  className,
  strokeWidth = 1.65,
}) => (
  <svg
    className={className}
    width={size}
    height={size}
    viewBox="0 0 24 24"
    fill="none"
    aria-hidden="true"
  >
    <path
      d="M3.5 7.5A2 2 0 0 1 5.5 5.5H9.6L11.4 7.5H18.5A2 2 0 0 1 20.5 9.5V16.5A2 2 0 0 1 18.5 18.5H5.5A2 2 0 0 1 3.5 16.5V7.5Z"
      stroke="currentColor"
      strokeWidth={strokeWidth}
      strokeLinejoin="round"
    />
  </svg>
);

export const SidebarToggleIcon: React.FC<IconProps> = ({
  size = 16,
  className,
  strokeWidth = 1.6,
}) => (
  <svg
    className={className}
    width={size}
    height={size}
    viewBox="0 0 24 24"
    fill="none"
    aria-hidden="true"
  >
    <rect
      x="3"
      y="4"
      width="18"
      height="16"
      rx="2.5"
      stroke="currentColor"
      strokeWidth={strokeWidth}
    />
    <path d="M9 4V20" stroke="currentColor" strokeWidth={strokeWidth} />
  </svg>
);

export const TargetIcon: React.FC<IconProps> = ({
  size = 13,
  className,
  strokeWidth = 1.7,
}) => (
  <svg
    className={className}
    width={size}
    height={size}
    viewBox="0 0 24 24"
    fill="none"
    aria-hidden="true"
  >
    <circle cx="12" cy="12" r="8.5" stroke="currentColor" strokeWidth={strokeWidth} />
    <circle cx="12" cy="12" r="4.5" stroke="currentColor" strokeWidth={strokeWidth} />
    <circle cx="12" cy="12" r="1.4" fill="currentColor" />
  </svg>
);

export const LayersIcon: React.FC<IconProps> = ({
  size = 13,
  className,
  strokeWidth = 1.7,
}) => (
  <svg
    className={className}
    width={size}
    height={size}
    viewBox="0 0 24 24"
    fill="none"
    aria-hidden="true"
  >
    <path
      d="M12 3.5L20 8L12 12.5L4 8L12 3.5Z"
      stroke="currentColor"
      strokeWidth={strokeWidth}
      strokeLinejoin="round"
    />
    <path
      d="M4 12.2L12 16.7L20 12.2"
      stroke="currentColor"
      strokeWidth={strokeWidth}
      strokeLinecap="round"
      strokeLinejoin="round"
    />
    <path
      d="M4 16.4L12 20.9L20 16.4"
      stroke="currentColor"
      strokeWidth={strokeWidth}
      strokeLinecap="round"
      strokeLinejoin="round"
    />
  </svg>
);

export const CloudSyncIcon: React.FC<IconProps> = ({
  size = 16,
  className,
  strokeWidth = 1.6,
}) => (
  <svg
    className={className}
    width={size}
    height={size}
    viewBox="0 0 24 24"
    fill="none"
    aria-hidden="true"
  >
    <path
      d="M20 12A8 8 0 1 1 17.65 6.35M20 4V9H15"
      stroke="currentColor"
      strokeWidth={strokeWidth}
      strokeLinecap="round"
      strokeLinejoin="round"
    />
  </svg>
);

export const HelpCircleIcon: React.FC<IconProps> = ({
  size = 15,
  className,
  strokeWidth = 1.6,
}) => (
  <svg
    className={className}
    width={size}
    height={size}
    viewBox="0 0 24 24"
    fill="none"
    aria-hidden="true"
  >
    <circle cx="12" cy="12" r="9" stroke="currentColor" strokeWidth={strokeWidth} />
    <path
      d="M9.6 9.4A2.5 2.5 0 0 1 14.5 10.1C14.5 11.7 12 12.1 12 13.7"
      stroke="currentColor"
      strokeWidth={strokeWidth}
      strokeLinecap="round"
    />
    <circle cx="12" cy="16.8" r="0.9" fill="currentColor" />
  </svg>
);

export const BookOpenIcon: React.FC<IconProps> = ({
  size = 16,
  className,
  strokeWidth = 1.6,
}) => (
  <svg
    className={className}
    width={size}
    height={size}
    viewBox="0 0 24 24"
    fill="none"
    aria-hidden="true"
  >
    <path
      d="M4.5 6.2C6.8 6.2 9.4 6.85 12 8.2C14.6 6.85 17.2 6.2 19.5 6.2V17.4C17.2 17.4 14.6 18.02 12 19.3C9.4 18.02 6.8 17.4 4.5 17.4V6.2Z"
      stroke="currentColor"
      strokeWidth={strokeWidth}
      strokeLinejoin="round"
    />
    <path
      d="M12 8.2V19.2"
      stroke="currentColor"
      strokeWidth={strokeWidth}
      strokeLinecap="round"
    />
  </svg>
);

export const ScratchNoteIcon: React.FC<IconProps> = ({
  size = 18,
  className,
  strokeWidth = 1.65,
}) => (
  <svg
    className={className}
    width={size}
    height={size}
    viewBox="0 0 24 24"
    fill="none"
    aria-hidden="true"
  >
    <path
      d="M16.2 3.8a2.2 2.2 0 0 1 3.1 3.1L8.1 18.1 4 19.2l1.1-4.1L16.2 3.8Z"
      fill="rgba(56, 189, 248, 0.24)"
      stroke="#7DD3FC"
      strokeWidth={strokeWidth}
      strokeLinecap="round"
      strokeLinejoin="round"
    />
    <path
      d="M14.2 5.8L17.3 8.9"
      stroke="#38BDF8"
      strokeWidth={strokeWidth}
      strokeLinecap="round"
    />
    <path
      d="M12.5 19.6H20"
      stroke="#38BDF8"
      strokeWidth={strokeWidth}
      strokeLinecap="round"
      strokeOpacity="0.85"
    />
    <path
      d="M6.2 4.4V7.2M4.8 5.8H7.6"
      stroke="#FCD34D"
      strokeWidth="1.5"
      strokeLinecap="round"
    />
  </svg>
);

export const DailyGoalIcon: React.FC<IconProps> = ({
  size = 18,
  className,
  strokeWidth = 1.65,
}) => (
  <svg
    className={className}
    width={size}
    height={size}
    viewBox="0 0 24 24"
    fill="none"
    aria-hidden="true"
  >
    <circle
      cx="12"
      cy="12"
      r="8.8"
      fill="rgba(251, 191, 36, 0.18)"
      stroke="#FCD34D"
      strokeWidth={strokeWidth}
    />
    <circle
      cx="12"
      cy="12"
      r="5.1"
      fill="rgba(251, 113, 133, 0.22)"
      stroke="#FB7185"
      strokeWidth={strokeWidth}
    />
    <circle cx="12" cy="12" r="2" fill="#FDA4AF" />
  </svg>
);

const TOMATO_BODY_PATH =
  'M12 7.6C10.1 6.7 7.1 7.1 5.6 9.3C4 11.7 4.3 15.8 6.5 18.4C8.1 20.3 10.2 20.7 12 20.3C13.8 20.7 15.9 20.3 17.5 18.4C19.7 15.8 20 11.7 18.4 9.3C16.9 7.1 13.9 6.7 12 7.6Z';
const TOMATO_FILL_TOP = 6.9;
const TOMATO_FILL_BOTTOM = 20.7;
const TOMATO_FILL_SPAN = TOMATO_FILL_BOTTOM - TOMATO_FILL_TOP;

export const PomodoroIcon: React.FC<PomodoroIconProps> = ({
  size = 18,
  className,
  strokeWidth = 1.6,
  progress,
  paused = false,
}) => {
  const uniqueId = useId();
  const clipId = `pomodoro-clip-${uniqueId}`;
  const gradId = `pomodoro-grad-${uniqueId}`;

  const hasProgress = typeof progress === 'number' && Number.isFinite(progress);
  const clampedProgress = hasProgress
    ? Math.min(1, Math.max(0, progress))
    : 0;
  const fillHeight = clampedProgress * TOMATO_FILL_SPAN;
  const fillY = TOMATO_FILL_BOTTOM - fillHeight;
  const showLiquidEdge = hasProgress && clampedProgress > 0.02 && clampedProgress < 0.98;

  return (
    <svg
      className={className}
      width={size}
      height={size}
      viewBox="0 0 24 24"
      fill="none"
      aria-hidden="true"
    >
      {hasProgress && (
        <defs>
          <clipPath id={clipId}>
            <path d={TOMATO_BODY_PATH} />
          </clipPath>
          <linearGradient id={gradId} x1="0" y1="0" x2="0" y2="1">
            <stop
              offset="0%"
              stopColor={paused ? '#FDA4AF' : '#FB7185'}
              stopOpacity={paused ? '0.62' : '0.92'}
            />
            <stop
              offset="100%"
              stopColor={paused ? '#F43F5E' : '#EF4444'}
              stopOpacity={paused ? '0.72' : '0.96'}
            />
          </linearGradient>
        </defs>
      )}

      {/* 番茄果身底色 */}
      <path
        d={TOMATO_BODY_PATH}
        fill={hasProgress ? 'rgba(244, 63, 94, 0.12)' : 'rgba(244, 63, 94, 0.24)'}
      />

      {/* 进度颜色自下而上填充 */}
      {hasProgress && fillHeight > 0 && (
        <g clipPath={`url(#${clipId})`}>
          <rect
            x="3"
            y={fillY}
            width="18"
            height={fillHeight + 0.5}
            fill={`url(#${gradId})`}
          />
          {showLiquidEdge && (
            <line
              x1="3.5"
              y1={fillY}
              x2="20.5"
              y2={fillY}
              stroke="rgba(255, 228, 230, 0.65)"
              strokeWidth="0.9"
            />
          )}
        </g>
      )}

      {/* 番茄果身轮廓 */}
      <path
        d={TOMATO_BODY_PATH}
        stroke={paused ? 'rgba(253, 164, 175, 0.78)' : '#FDA4AF'}
        strokeWidth={strokeWidth}
        strokeLinecap="round"
        strokeLinejoin="round"
      />

      {/* 静态图标点缀微弱高光 */}
      {!hasProgress && (
        <path
          d="M8.1 10.6C7.5 11.4 7.3 12.6 7.6 13.7"
          stroke="rgba(255, 241, 242, 0.58)"
          strokeWidth="1.25"
          strokeLinecap="round"
        />
      )}

      {/* 翠绿果蒂与萼叶 */}
      <path
        d="M12 7.6C12 5.7 12.6 4.2 13.8 3.3"
        stroke="#6EE7B7"
        strokeWidth={strokeWidth}
        strokeLinecap="round"
      />
      <path
        d="M12 7.6C10.8 6.1 9.2 5.5 7.9 5.9M12 7.6C13.2 6.1 14.8 5.5 16.1 5.9"
        stroke="#34D399"
        strokeWidth={strokeWidth}
        strokeLinecap="round"
        strokeLinejoin="round"
      />
    </svg>
  );
};

export const HeadingOneIcon: React.FC<IconProps> = ({
  size = 15,
  className,
  strokeWidth = 1.7,
}) => (
  <svg
    className={className}
    width={size}
    height={size}
    viewBox="0 0 24 24"
    fill="none"
    aria-hidden="true"
  >
    <path
      d="M4 6V18M12 6V18M4 12H12M17 10L19.5 8V18"
      stroke="currentColor"
      strokeWidth={strokeWidth}
      strokeLinecap="round"
      strokeLinejoin="round"
    />
  </svg>
);

export const HeadingTwoIcon: React.FC<IconProps> = ({
  size = 15,
  className,
  strokeWidth = 1.7,
}) => (
  <svg
    className={className}
    width={size}
    height={size}
    viewBox="0 0 24 24"
    fill="none"
    aria-hidden="true"
  >
    <path
      d="M4 6V18M12 6V18M4 12H12M16 10.5C16 9.12 17.12 8 18.5 8C19.88 8 21 9.12 21 10.5C21 11.4 20.5 12.1 19.6 12.8L16 18H21"
      stroke="currentColor"
      strokeWidth={strokeWidth}
      strokeLinecap="round"
      strokeLinejoin="round"
    />
  </svg>
);

export interface StarIconProps extends IconProps {
  filled?: boolean;
}

export const StarIcon: React.FC<StarIconProps> = ({
  size = 15,
  className,
  strokeWidth = 1.7,
  filled = false,
}) => (
  <svg
    className={className}
    width={size}
    height={size}
    viewBox="0 0 24 24"
    fill={filled ? 'currentColor' : 'none'}
    aria-hidden="true"
  >
    <path
      d="M12 3.6L14.55 8.76L20.25 9.59L16.12 13.61L17.1 19.29L12 16.61L6.9 19.29L7.88 13.61L3.75 9.59L9.45 8.76L12 3.6Z"
      stroke="currentColor"
      strokeWidth={strokeWidth}
      strokeLinecap="round"
      strokeLinejoin="round"
    />
  </svg>
);

export const OutlineIcon: React.FC<IconProps> = ({
  size = 15,
  className,
  strokeWidth = 1.7,
}) => (
  <svg
    className={className}
    width={size}
    height={size}
    viewBox="0 0 24 24"
    fill="none"
    aria-hidden="true"
  >
    <path
      d="M9 6H20M9 12H20M9 18H20"
      stroke="currentColor"
      strokeWidth={strokeWidth}
      strokeLinecap="round"
    />
    <circle cx="4.5" cy="6" r="1.2" fill="currentColor" />
    <circle cx="4.5" cy="12" r="1.2" fill="currentColor" />
    <circle cx="4.5" cy="18" r="1.2" fill="currentColor" />
  </svg>
);

export const LanTransferIcon: React.FC<IconProps> = ({
  size = 18,
  className,
  strokeWidth = 1.65,
}) => (
  <svg
    className={className}
    width={size}
    height={size}
    viewBox="0 0 24 24"
    fill="none"
    aria-hidden="true"
  >
    <path
      d="M4.5 8.5H19.5M19.5 8.5L15.5 4.5M19.5 8.5L15.5 12.5"
      stroke="currentColor"
      strokeWidth={strokeWidth}
      strokeLinecap="round"
      strokeLinejoin="round"
    />
    <path
      d="M19.5 15.5H4.5M4.5 15.5L8.5 11.5M4.5 15.5L8.5 19.5"
      stroke="currentColor"
      strokeWidth={strokeWidth}
      strokeLinecap="round"
      strokeLinejoin="round"
    />
  </svg>
);

export const QrCodeIcon: React.FC<IconProps> = ({
  size = 16,
  className,
  strokeWidth = 1.7,
}) => (
  <svg
    className={className}
    width={size}
    height={size}
    viewBox="0 0 24 24"
    fill="none"
    aria-hidden="true"
  >
    <rect
      x="3.5"
      y="3.5"
      width="6.5"
      height="6.5"
      rx="1.2"
      stroke="currentColor"
      strokeWidth={strokeWidth}
    />
    <rect
      x="14"
      y="3.5"
      width="6.5"
      height="6.5"
      rx="1.2"
      stroke="currentColor"
      strokeWidth={strokeWidth}
    />
    <rect
      x="3.5"
      y="14"
      width="6.5"
      height="6.5"
      rx="1.2"
      stroke="currentColor"
      strokeWidth={strokeWidth}
    />
    <path
      d="M14 14H17.5V17.5M20.5 14V20.5H14"
      stroke="currentColor"
      strokeWidth={strokeWidth}
      strokeLinecap="round"
      strokeLinejoin="round"
    />
  </svg>
);

export const ImportIcon: React.FC<IconProps> = ({
  size = 15,
  className,
  strokeWidth = 1.7,
}) => (
  <svg
    className={className}
    width={size}
    height={size}
    viewBox="0 0 24 24"
    fill="none"
    aria-hidden="true"
  >
    <path
      d="M12 3.5V14.5M12 14.5L7.75 10.25M12 14.5L16.25 10.25"
      stroke="currentColor"
      strokeWidth={strokeWidth}
      strokeLinecap="round"
      strokeLinejoin="round"
    />
    <path
      d="M4.5 15.5V18A2.5 2.5 0 0 0 7 20.5H17A2.5 2.5 0 0 0 19.5 18V15.5"
      stroke="currentColor"
      strokeWidth={strokeWidth}
      strokeLinecap="round"
      strokeLinejoin="round"
    />
  </svg>
);

export const ExportIcon: React.FC<IconProps> = ({
  size = 15,
  className,
  strokeWidth = 1.7,
}) => (
  <svg
    className={className}
    width={size}
    height={size}
    viewBox="0 0 24 24"
    fill="none"
    aria-hidden="true"
  >
    <path
      d="M12 14.5V3.5M12 3.5L7.75 7.75M12 3.5L16.25 7.75"
      stroke="currentColor"
      strokeWidth={strokeWidth}
      strokeLinecap="round"
      strokeLinejoin="round"
    />
    <path
      d="M4.5 15.5V18A2.5 2.5 0 0 0 7 20.5H17A2.5 2.5 0 0 0 19.5 18V15.5"
      stroke="currentColor"
      strokeWidth={strokeWidth}
      strokeLinecap="round"
      strokeLinejoin="round"
    />
  </svg>
);

export interface PlugIconProps extends IconProps {
  active?: boolean;
}

export const PlugIcon: React.FC<PlugIconProps> = ({
  size = 15,
  className,
  strokeWidth = 1.7,
  active = false,
}) => (
  <svg
    className={className}
    width={size}
    height={size}
    viewBox="0 0 24 24"
    fill="none"
    aria-hidden="true"
  >
    {active ? (
      <>
        <path
          d="M12 21V16.5"
          stroke="currentColor"
          strokeWidth={strokeWidth}
          strokeLinecap="round"
        />
        <path
          d="M9 3.5V8M15 3.5V8"
          stroke="currentColor"
          strokeWidth={strokeWidth}
          strokeLinecap="round"
        />
        <path
          d="M7 8H17V11.5A5 5 0 0 1 7 11.5V8Z"
          stroke="currentColor"
          strokeWidth={strokeWidth}
          strokeLinejoin="round"
        />
        <circle
          className="plug-icon-core"
          cx="12"
          cy="11.5"
          r="1.6"
          fill="currentColor"
        />
      </>
    ) : (
      <>
        <path
          d="M4 20L7.5 16.5M20 4L16.5 7.5"
          stroke="currentColor"
          strokeWidth={strokeWidth}
          strokeLinecap="round"
        />
        <path
          d="M6.5 10.5L13.5 17.5L10.8 19.3A2.4 2.4 0 0 1 7.4 19.1L4.9 16.6A2.4 2.4 0 0 1 4.7 13.2L6.5 10.5Z"
          stroke="currentColor"
          strokeWidth={strokeWidth}
          strokeLinejoin="round"
        />
        <path
          d="M9 12L11 10M12 15L14 13"
          stroke="currentColor"
          strokeWidth={strokeWidth}
          strokeLinecap="round"
        />
        <path
          d="M12.5 5.5L18.5 11.5"
          stroke="currentColor"
          strokeWidth={strokeWidth}
          strokeLinecap="round"
        />
      </>
    )}
  </svg>
);
