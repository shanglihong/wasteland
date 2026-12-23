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
