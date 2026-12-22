import { useSyncExternalStore } from 'react';
import type { DailyGoal } from './types';

const STORAGE_KEY = 'wasteland.daily_goal.v1';

function getLocalDateKey(now: Date = new Date()): string {
  const year = now.getFullYear();
  const month = String(now.getMonth() + 1).padStart(2, '0');
  const day = String(now.getDate()).padStart(2, '0');
  return `${year}-${month}-${day}`;
}

function isValidDailyGoal(value: unknown): value is DailyGoal {
  if (!value || typeof value !== 'object') {
    return false;
  }
  const candidate = value as Record<string, unknown>;
  return (
    typeof candidate.content === 'string' &&
    candidate.content.trim().length > 0 &&
    typeof candidate.dateKey === 'string' &&
    typeof candidate.updatedAt === 'string'
  );
}

function readGoalFromStorage(): DailyGoal | null {
  if (typeof window === 'undefined') {
    return null;
  }
  try {
    const raw = window.localStorage.getItem(STORAGE_KEY);
    if (!raw) {
      return null;
    }
    const parsed: unknown = JSON.parse(raw);
    if (!isValidDailyGoal(parsed)) {
      return null;
    }
    // 跨自然日自动清空，保证每天重新聚焦
    if (parsed.dateKey !== getLocalDateKey()) {
      window.localStorage.removeItem(STORAGE_KEY);
      return null;
    }
    return parsed;
  } catch {
    return null;
  }
}

function writeGoalToStorage(goal: DailyGoal | null): void {
  if (typeof window === 'undefined') {
    return;
  }
  try {
    if (goal === null) {
      window.localStorage.removeItem(STORAGE_KEY);
    } else {
      window.localStorage.setItem(STORAGE_KEY, JSON.stringify(goal));
    }
  } catch {
    // 忽略配额或隐私模式下的存储异常
  }
}

let goalCache: DailyGoal | null = readGoalFromStorage();
const listeners = new Set<() => void>();
let lifecycleListenersAttached = false;

function emitChange(): void {
  for (const listener of listeners) {
    listener();
  }
}

function expireIfCrossedDay(): void {
  if (goalCache && goalCache.dateKey !== getLocalDateKey()) {
    goalCache = null;
    writeGoalToStorage(null);
    emitChange();
  }
}

function ensureLifecycleListeners(): void {
  if (lifecycleListenersAttached || typeof window === 'undefined') {
    return;
  }
  lifecycleListenersAttached = true;

  window.addEventListener('storage', (event: StorageEvent) => {
    if (event.key !== STORAGE_KEY) {
      return;
    }
    goalCache = readGoalFromStorage();
    emitChange();
  });

  document.addEventListener('visibilitychange', () => {
    if (document.visibilityState === 'visible') {
      expireIfCrossedDay();
    }
  });
}

function subscribe(listener: () => void): () => void {
  ensureLifecycleListeners();
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

function getSnapshot(): DailyGoal | null {
  return goalCache;
}

export function setDailyGoal(rawContent: string): DailyGoal | null {
  const content = rawContent.trim();
  if (!content) {
    return null;
  }

  const next: DailyGoal = {
    content,
    dateKey: getLocalDateKey(),
    updatedAt: new Date().toISOString(),
  };

  goalCache = next;
  writeGoalToStorage(next);
  emitChange();
  return next;
}

export function completeDailyGoal(): void {
  if (goalCache === null) {
    return;
  }
  goalCache = null;
  writeGoalToStorage(null);
  emitChange();
}

export function useDailyGoal(): DailyGoal | null {
  return useSyncExternalStore(subscribe, getSnapshot, getSnapshot);
}
