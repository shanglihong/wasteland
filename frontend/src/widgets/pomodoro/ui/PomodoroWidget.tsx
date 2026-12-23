import React, { useEffect, useRef, useState } from 'react';
import { PomodoroIcon, toast } from '@/shared/ui';
import {
  cancelPomodoro,
  formatCountdown,
  onPomodoroComplete,
  onPomodoroStart,
  resetPomodoro,
  togglePomodoroPause,
  togglePomodoroSound,
  unlockPomodoroAudio,
  usePomodoro,
} from '@/entities/pomodoro';
import { PomodoroFocusOverlay } from './PomodoroFocusOverlay';
import { DismissIcon, ExpandIcon } from './PomodoroIcons';
import './PomodoroWidget.css';

export const PomodoroWidget: React.FC = () => {
  const pomodoro = usePomodoro();
  const [isExpanded, setIsExpanded] = useState(false);
  const baseTitleRef = useRef<string | null>(null);
  const expandBtnRef = useRef<HTMLButtonElement>(null);

  useEffect(() => {
    const offStart = onPomodoroStart(() => {
      setIsExpanded(true);
    });
    const offComplete = onPomodoroComplete(() => {
      toast.success('专注完成');
    });
    return () => {
      offStart();
      offComplete();
    };
  }, []);

  useEffect(() => {
    if (pomodoro.status === 'idle') {
      setIsExpanded(false);
    }
  }, [pomodoro.status]);

  // 页面刷新续接进行中的番茄钟时，借助首次用户手势静默解锁音频上下文
  useEffect(() => {
    if (pomodoro.status !== 'running' || !pomodoro.soundEnabled) {
      return;
    }
    const handleUnlock = () => {
      unlockPomodoroAudio();
    };
    window.addEventListener('pointerdown', handleUnlock, {
      once: true,
      passive: true,
    });
    window.addEventListener('keydown', handleUnlock, {
      once: true,
      passive: true,
    });
    return () => {
      window.removeEventListener('pointerdown', handleUnlock);
      window.removeEventListener('keydown', handleUnlock);
    };
  }, [pomodoro.status, pomodoro.soundEnabled]);

  useEffect(() => {
    if (typeof document === 'undefined') {
      return;
    }

    if (pomodoro.status === 'idle') {
      if (baseTitleRef.current !== null) {
        document.title = baseTitleRef.current;
        baseTitleRef.current = null;
      }
      return;
    }

    if (baseTitleRef.current === null) {
      baseTitleRef.current = document.title;
    }

    const countdown = formatCountdown(pomodoro.remainingSeconds);
    const prefix =
      pomodoro.status === 'paused' ? `已暂停 ${countdown}` : countdown;
    document.title = `${prefix} · ${baseTitleRef.current}`;
  }, [pomodoro.status, pomodoro.remainingSeconds]);

  useEffect(() => {
    return () => {
      if (typeof document !== 'undefined' && baseTitleRef.current !== null) {
        document.title = baseTitleRef.current;
        baseTitleRef.current = null;
      }
    };
  }, []);

  if (pomodoro.status === 'idle') {
    return null;
  }

  const isPaused = pomodoro.status === 'paused';
  const countdown = formatCountdown(pomodoro.remainingSeconds);
  const percent = Math.round(pomodoro.progress * 100);

  const handleToggleSound = () => {
    const enabled = togglePomodoroSound();
    toast.info(enabled ? '已开启提示音' : '已静音');
  };

  const handleReset = () => {
    resetPomodoro();
    toast.info('已重置');
  };

  const handleCancel = () => {
    setIsExpanded(false);
    cancelPomodoro();
    toast.info('已结束专注');
  };

  const handleCollapse = (restoreFocus = false) => {
    setIsExpanded(false);
    if (restoreFocus) {
      window.requestAnimationFrame(() => {
        expandBtnRef.current?.focus();
      });
    }
  };

  return (
    <>
      <div
        className={`pomodoro-pill${isPaused ? ' is-paused' : ''}`}
        role="group"
        aria-label="番茄钟"
      >
        <button
          type="button"
          className="pomodoro-main-btn"
          onClick={togglePomodoroPause}
          aria-pressed={isPaused}
          aria-label={
            isPaused
              ? `番茄钟已暂停，剩余 ${countdown}，进度 ${percent}%，点击继续`
              : `番茄钟进行中，剩余 ${countdown}，进度 ${percent}%，点击暂停`
          }
          title={isPaused ? '点击继续专注' : '点击暂停专注'}
        >
          <PomodoroIcon
            className="pomodoro-icon"
            progress={pomodoro.progress}
            paused={isPaused}
          />
          <span className="pomodoro-time">{countdown}</span>
          {isPaused && <span className="pomodoro-paused-tag">已暂停</span>}
        </button>

        <div className="pomodoro-pill-actions">
          <button
            ref={expandBtnRef}
            type="button"
            className="pomodoro-action-btn"
            onClick={() => {
              if (pomodoro.soundEnabled) {
                unlockPomodoroAudio();
              }
              setIsExpanded(true);
            }}
            aria-label="放大番茄钟至全屏专注"
            title="放大专注"
          >
            <ExpandIcon className="pomodoro-action-icon" />
          </button>

          <button
            type="button"
            className="pomodoro-action-btn"
            onClick={handleCancel}
            aria-label="结束番茄钟"
            title="结束专注"
          >
            <DismissIcon className="pomodoro-action-icon" />
          </button>
        </div>

        <span className="pomodoro-progress-layer" aria-hidden="true">
          <span className="pomodoro-progress-track">
            <span
              className="pomodoro-progress-fill"
              style={{ transform: `scaleX(${pomodoro.progress})` }}
            />
          </span>
        </span>
      </div>

      <PomodoroFocusOverlay
        isOpen={isExpanded}
        pomodoro={pomodoro}
        onCollapse={handleCollapse}
        onTogglePause={togglePomodoroPause}
        onToggleSound={handleToggleSound}
        onReset={handleReset}
        onCancel={handleCancel}
      />
    </>
  );
};
