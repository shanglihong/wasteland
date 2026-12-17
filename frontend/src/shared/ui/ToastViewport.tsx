import React, { useCallback, useEffect, useRef } from 'react';
import { FeedbackBubble } from './FeedbackBubble';
import { dismissToast, useToasts, type ToastItem } from './toastStore';
import './ToastViewport.css';

interface ToastEntryProps {
  item: ToastItem;
}

const MIN_RESUME_DELAY_MS = 800;

const ToastEntry: React.FC<ToastEntryProps> = ({ item }) => {
  const remainingRef = useRef(item.durationMs);
  const startedAtRef = useRef<number | null>(null);
  const timerRef = useRef<number | null>(null);
  const hoveredRef = useRef(false);
  const focusedRef = useRef(false);

  const clearTimer = useCallback(() => {
    if (timerRef.current !== null) {
      window.clearTimeout(timerRef.current);
      timerRef.current = null;
    }
  }, []);

  const startTimer = useCallback(
    (delayMs: number) => {
      clearTimer();
      if (delayMs <= 0) {
        return;
      }
      startedAtRef.current = Date.now();
      timerRef.current = window.setTimeout(() => {
        timerRef.current = null;
        dismissToast(item.id);
      }, delayMs);
    },
    [clearTimer, item.id],
  );

  const pauseCountdown = useCallback(() => {
    clearTimer();
    if (startedAtRef.current !== null) {
      const elapsed = Date.now() - startedAtRef.current;
      remainingRef.current = Math.max(
        MIN_RESUME_DELAY_MS,
        remainingRef.current - elapsed,
      );
      startedAtRef.current = null;
    }
  }, [clearTimer]);

  const resumeCountdownIfIdle = useCallback(() => {
    if (hoveredRef.current || focusedRef.current) {
      return;
    }
    startTimer(remainingRef.current);
  }, [startTimer]);

  useEffect(() => {
    remainingRef.current = item.durationMs;
    if (!hoveredRef.current && !focusedRef.current) {
      startTimer(remainingRef.current);
    }
    return () => {
      clearTimer();
    };
  }, [clearTimer, item.durationMs, item.updatedAt, startTimer]);

  return (
    <div
      className="toast-entry"
      onMouseEnter={() => {
        hoveredRef.current = true;
        pauseCountdown();
      }}
      onMouseLeave={() => {
        hoveredRef.current = false;
        resumeCountdownIfIdle();
      }}
      onFocus={() => {
        focusedRef.current = true;
        pauseCountdown();
      }}
      onBlur={(event) => {
        if (event.currentTarget.contains(event.relatedTarget as Node | null)) {
          return;
        }
        focusedRef.current = false;
        resumeCountdownIfIdle();
      }}
    >
      <FeedbackBubble
        tone={item.tone}
        message={item.message}
        multiline
        animated={false}
        onClose={() => dismissToast(item.id)}
      />
    </div>
  );
};

export const ToastViewport: React.FC = () => {
  const items = useToasts();

  if (items.length === 0) {
    return null;
  }

  return (
    <div className="toast-viewport" role="region" aria-label="系统通知">
      {items.map((item) => (
        <ToastEntry key={item.id} item={item} />
      ))}
    </div>
  );
};
