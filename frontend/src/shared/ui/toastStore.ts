import { useSyncExternalStore } from 'react';
import type { FeedbackTone } from './FeedbackBubble';

export interface ToastItem {
  id: string;
  tone: FeedbackTone;
  message: string;
  durationMs: number;
  updatedAt: number;
}

const DEFAULT_DURATION_BY_TONE: Record<FeedbackTone, number> = {
  info: 3000,
  success: 3000,
  error: 5500,
};

const MAX_VISIBLE_TOASTS = 3;

let nextToastSeq = 1;
let toasts: ToastItem[] = [];
const listeners = new Set<() => void>();

function emitChange(): void {
  for (const listener of listeners) {
    listener();
  }
}

function subscribe(listener: () => void): () => void {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

function getSnapshot(): readonly ToastItem[] {
  return toasts;
}

export function showToast(
  tone: FeedbackTone,
  rawMessage: string,
  durationMs?: number,
): string {
  const message = rawMessage.trim();
  if (!message) {
    return '';
  }

  const resolvedDuration = durationMs ?? DEFAULT_DURATION_BY_TONE[tone];
  const now = Date.now();

  // 同类同文案去重：刷新计时并移至队列末尾，避免短时间刷屏
  const existing = toasts.find(
    (item) => item.tone === tone && item.message === message,
  );
  if (existing) {
    const refreshed: ToastItem = {
      ...existing,
      durationMs: resolvedDuration,
      updatedAt: now,
    };
    toasts = [...toasts.filter((item) => item.id !== existing.id), refreshed];
    emitChange();
    return refreshed.id;
  }

  const id = `toast-${nextToastSeq}`;
  nextToastSeq += 1;

  const created: ToastItem = {
    id,
    tone,
    message,
    durationMs: resolvedDuration,
    updatedAt: now,
  };

  toasts = [...toasts.slice(-(MAX_VISIBLE_TOASTS - 1)), created];
  emitChange();
  return id;
}

export function dismissToast(id: string): void {
  const next = toasts.filter((item) => item.id !== id);
  if (next.length === toasts.length) {
    return;
  }
  toasts = next;
  emitChange();
}

export const toast = {
  info: (message: string, durationMs?: number) =>
    showToast('info', message, durationMs),
  success: (message: string, durationMs?: number) =>
    showToast('success', message, durationMs),
  error: (message: string, durationMs?: number) =>
    showToast('error', message, durationMs),
  dismiss: dismissToast,
};

export function useToasts(): readonly ToastItem[] {
  return useSyncExternalStore(subscribe, getSnapshot, getSnapshot);
}
