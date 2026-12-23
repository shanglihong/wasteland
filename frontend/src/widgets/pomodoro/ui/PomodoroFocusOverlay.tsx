import React, { useId, useRef } from 'react';
import { createPortal } from 'react-dom';
import { useModalDialog } from '@/shared/lib';
import { PomodoroIcon } from '@/shared/ui';
import { formatCountdown, type PomodoroState } from '@/entities/pomodoro';
import {
  DismissIcon,
  MinimizeIcon,
  PauseIcon,
  PlayIcon,
  ResetIcon,
  VolumeOffIcon,
  VolumeOnIcon,
} from './PomodoroIcons';
import './PomodoroFocusOverlay.css';

const DIAL_SIZE = 320;
const DIAL_CENTER = DIAL_SIZE / 2;
const RING_RADIUS = 146;
const RING_CIRCUMFERENCE = 2 * Math.PI * RING_RADIUS;
const TICK_RADIUS = 135;
const TICK_CIRCUMFERENCE = 2 * Math.PI * TICK_RADIUS;
const TICK_DASH = 1.25;
const TICK_GAP = TICK_CIRCUMFERENCE / 60 - TICK_DASH;

export interface PomodoroFocusOverlayProps {
  isOpen: boolean;
  pomodoro: PomodoroState;
  onCollapse: (restoreFocus?: boolean) => void;
  onTogglePause: () => void;
  onToggleSound: () => void;
  onReset: () => void;
  onCancel: () => void;
}

export const PomodoroFocusOverlay: React.FC<PomodoroFocusOverlayProps> = ({
  isOpen,
  pomodoro,
  onCollapse,
  onTogglePause,
  onToggleSound,
  onReset,
  onCancel,
}) => {
  const overlayRef = useRef<HTMLDivElement>(null);
  const ringGradId = `pomodoro-ring-grad-${useId()}`;

  useModalDialog({
    isOpen,
    panelRef: overlayRef,
    onEscape: () => onCollapse(true),
  });

  if (!isOpen || pomodoro.status === 'idle' || typeof document === 'undefined') {
    return null;
  }

  const isPaused = pomodoro.status === 'paused';
  const countdown = formatCountdown(pomodoro.remainingSeconds);
  const clampedProgress = Math.min(1, Math.max(0, pomodoro.progress));
  const percent = Math.round(clampedProgress * 100);
  const dashOffset = RING_CIRCUMFERENCE * (1 - clampedProgress);
  const isAtStart = pomodoro.remainingSeconds >= pomodoro.totalSeconds;

  const tipAngle = clampedProgress * 2 * Math.PI - Math.PI / 2;
  const tipX = DIAL_CENTER + RING_RADIUS * Math.cos(tipAngle);
  const tipY = DIAL_CENTER + RING_RADIUS * Math.sin(tipAngle);
  const showTipDot = clampedProgress > 0.005 && clampedProgress < 0.998;

  const handleResetClick = () => {
    onReset();
    overlayRef.current?.focus();
  };

  const handleKeyDown = (event: React.KeyboardEvent<HTMLDivElement>) => {
    if (event.key === ' ' && event.target === overlayRef.current) {
      event.preventDefault();
      onTogglePause();
    }
  };

  return createPortal(
    <div
      ref={overlayRef}
      className={`pomodoro-focus-overlay${isPaused ? ' is-paused' : ''}`}
      role="dialog"
      aria-modal="true"
      aria-label="番茄钟专注模式"
      tabIndex={-1}
      onKeyDown={handleKeyDown}
    >
      <div className="pomodoro-focus-top-actions">
        <button
          type="button"
          className={`pomodoro-focus-top-btn${!pomodoro.soundEnabled ? ' is-muted' : ''}`}
          onClick={onToggleSound}
          aria-pressed={!pomodoro.soundEnabled}
          aria-label={
            pomodoro.soundEnabled ? '关闭完成提示音' : '开启完成提示音'
          }
          title={pomodoro.soundEnabled ? '完成提示音：已开启' : '完成提示音：已静音'}
        >
          {pomodoro.soundEnabled ? (
            <VolumeOnIcon className="pomodoro-focus-top-icon" />
          ) : (
            <VolumeOffIcon className="pomodoro-focus-top-icon" />
          )}
        </button>

        <button
          type="button"
          className="pomodoro-focus-top-btn"
          onClick={() => onCollapse(true)}
          aria-label="缩小番茄钟"
          title="缩小（Esc）"
        >
          <MinimizeIcon className="pomodoro-focus-top-icon" />
        </button>
      </div>

      <div className="pomodoro-focus-stage">
        <div
          className="pomodoro-dial"
          role="progressbar"
          aria-label="专注进度"
          aria-valuemin={0}
          aria-valuemax={100}
          aria-valuenow={percent}
        >
          <svg
            className="pomodoro-dial-svg"
            viewBox={`0 0 ${DIAL_SIZE} ${DIAL_SIZE}`}
            fill="none"
            aria-hidden="true"
          >
            <defs>
              <linearGradient
                id={ringGradId}
                x1="0%"
                y1="0%"
                x2="100%"
                y2="100%"
              >
                <stop offset="0%" stopColor="#FDA4AF" />
                <stop offset="52%" stopColor="#FB7185" />
                <stop offset="100%" stopColor="#EF4444" />
              </linearGradient>
            </defs>

            <circle
              className="pomodoro-dial-ticks"
              cx={DIAL_CENTER}
              cy={DIAL_CENTER}
              r={TICK_RADIUS}
              strokeWidth="2.5"
              strokeDasharray={`${TICK_DASH} ${TICK_GAP}`}
              transform={`rotate(-90 ${DIAL_CENTER} ${DIAL_CENTER})`}
            />

            <circle
              className="pomodoro-dial-track"
              cx={DIAL_CENTER}
              cy={DIAL_CENTER}
              r={RING_RADIUS}
              strokeWidth="3.5"
            />

            <circle
              className={`pomodoro-dial-arc${clampedProgress > 0 ? ' is-visible' : ''}`}
              cx={DIAL_CENTER}
              cy={DIAL_CENTER}
              r={RING_RADIUS}
              stroke={`url(#${ringGradId})`}
              strokeWidth="4"
              strokeLinecap="round"
              strokeDasharray={RING_CIRCUMFERENCE}
              strokeDashoffset={dashOffset}
              transform={`rotate(-90 ${DIAL_CENTER} ${DIAL_CENTER})`}
            />

            {showTipDot && (
              <circle
                className="pomodoro-dial-tip"
                cx={tipX}
                cy={tipY}
                r="3.2"
              />
            )}
          </svg>

          <div className="pomodoro-dial-content">
            <PomodoroIcon
              className="pomodoro-dial-tomato"
              progress={clampedProgress}
              paused={isPaused}
              strokeWidth={1.35}
            />

            <time className="pomodoro-dial-time" aria-live="off">
              {countdown}
            </time>

            <div className="pomodoro-dial-meta">
              <span className="pomodoro-dial-dot" aria-hidden="true" />
              <span>{isPaused ? '已暂停' : '专注中'}</span>
              <span className="pomodoro-dial-sep" aria-hidden="true">
                ·
              </span>
              <span className="pomodoro-dial-percent">{percent}%</span>
            </div>
          </div>
        </div>

        <div className="pomodoro-focus-dock" role="group" aria-label="专注控制">
          <button
            type="button"
            className="pomodoro-dock-icon-btn"
            onClick={handleResetClick}
            disabled={isAtStart}
            aria-label="重置番茄钟"
            title="重置"
          >
            <ResetIcon className="pomodoro-dock-icon" />
          </button>

          <button
            type="button"
            className="pomodoro-dock-primary-btn"
            onClick={onTogglePause}
            aria-pressed={isPaused}
            aria-label={isPaused ? '继续专注' : '暂停专注'}
          >
            {isPaused ? (
              <PlayIcon className="pomodoro-dock-primary-icon" />
            ) : (
              <PauseIcon className="pomodoro-dock-primary-icon" />
            )}
            <span>{isPaused ? '继续' : '暂停'}</span>
          </button>

          <button
            type="button"
            className="pomodoro-dock-icon-btn is-danger"
            onClick={onCancel}
            aria-label="结束番茄钟"
            title="结束专注"
          >
            <DismissIcon className="pomodoro-dock-icon" />
          </button>
        </div>
      </div>
    </div>,
    document.body,
  );
};
