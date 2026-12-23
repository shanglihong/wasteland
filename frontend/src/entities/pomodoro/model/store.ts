import { useSyncExternalStore } from 'react';
import {
  DEFAULT_POMODORO_MINUTES,
  MAX_POMODORO_MINUTES,
  MIN_POMODORO_MINUTES,
} from '../lib/duration';
import {
  playPomodoroCompleteSound,
  playPomodoroPreviewSound,
  unlockPomodoroAudio,
} from '../lib/sound';
import type { PomodoroSession, PomodoroState } from './types';

const STORAGE_KEY = 'wasteland.pomodoro.v1';
const SOUND_STORAGE_KEY = 'wasteland.pomodoro.sound.v1';

function readSoundEnabledFromStorage(): boolean {
  if (typeof window === 'undefined') {
    return true;
  }
  try {
    return window.localStorage.getItem(SOUND_STORAGE_KEY) !== '0';
  } catch {
    return true;
  }
}

function writeSoundEnabledToStorage(enabled: boolean): void {
  if (typeof window === 'undefined') {
    return;
  }
  try {
    window.localStorage.setItem(SOUND_STORAGE_KEY, enabled ? '1' : '0');
  } catch {
    // 忽略存储异常
  }
}

function isValidSession(value: unknown): value is PomodoroSession {
  if (!value || typeof value !== 'object') {
    return false;
  }
  const candidate = value as Record<string, unknown>;
  if (
    typeof candidate.totalSeconds !== 'number' ||
    !Number.isFinite(candidate.totalSeconds) ||
    candidate.totalSeconds <= 0
  ) {
    return false;
  }
  if (candidate.status === 'running') {
    return (
      typeof candidate.endAt === 'number' && Number.isFinite(candidate.endAt)
    );
  }
  if (candidate.status === 'paused') {
    return (
      typeof candidate.remainingSeconds === 'number' &&
      Number.isFinite(candidate.remainingSeconds) &&
      candidate.remainingSeconds > 0 &&
      candidate.remainingSeconds <= candidate.totalSeconds
    );
  }
  return false;
}

function readRawSessionFromStorage(): PomodoroSession | null {
  if (typeof window === 'undefined') {
    return null;
  }
  try {
    const raw = window.localStorage.getItem(STORAGE_KEY);
    if (!raw) {
      return null;
    }
    const parsed: unknown = JSON.parse(raw);
    if (!isValidSession(parsed)) {
      window.localStorage.removeItem(STORAGE_KEY);
      return null;
    }
    return parsed;
  } catch {
    return null;
  }
}

function readInitialSession(): PomodoroSession | null {
  const session = readRawSessionFromStorage();
  if (!session) {
    return null;
  }
  // 页面初始化时若已过期，静默清理，避免打开页面突兀响铃
  if (session.status === 'running' && session.endAt <= Date.now()) {
    writeSessionToStorage(null);
    return null;
  }
  return session;
}

function writeSessionToStorage(session: PomodoroSession | null): void {
  if (typeof window === 'undefined') {
    return;
  }
  try {
    if (session === null) {
      window.localStorage.removeItem(STORAGE_KEY);
    } else {
      window.localStorage.setItem(STORAGE_KEY, JSON.stringify(session));
    }
  } catch {
    // 忽略配额或隐私模式下的存储异常
  }
}

function computeState(
  session: PomodoroSession | null,
  now: number,
  soundEnabled: boolean,
): PomodoroState {
  if (!session) {
    return {
      status: 'idle',
      totalSeconds: 0,
      remainingSeconds: 0,
      progress: 0,
      soundEnabled,
    };
  }

  const remainingSeconds =
    session.status === 'running'
      ? Math.max(0, Math.ceil((session.endAt - now) / 1000))
      : Math.max(0, Math.ceil(session.remainingSeconds));

  const progress =
    session.totalSeconds > 0
      ? Math.min(1, Math.max(0, 1 - remainingSeconds / session.totalSeconds))
      : 1;

  return {
    status: session.status,
    totalSeconds: session.totalSeconds,
    remainingSeconds,
    progress,
    soundEnabled,
  };
}

let sessionCache: PomodoroSession | null = readInitialSession();
let soundEnabledCache: boolean = readSoundEnabledFromStorage();
let stateCache: PomodoroState = computeState(
  sessionCache,
  Date.now(),
  soundEnabledCache,
);
const stateListeners = new Set<() => void>();
const startListeners = new Set<() => void>();
const completeListeners = new Set<() => void>();
let lifecycleAttached = false;
let tickTimerId: number | undefined;

function emitStateChange(): void {
  for (const listener of stateListeners) {
    listener();
  }
}

function emitStart(): void {
  for (const listener of startListeners) {
    listener();
  }
}

function emitComplete(): void {
  for (const listener of completeListeners) {
    listener();
  }
}

function clearTickTimer(): void {
  if (tickTimerId !== undefined && typeof window !== 'undefined') {
    window.clearTimeout(tickTimerId);
    tickTimerId = undefined;
  }
}

function updateStateCache(next: PomodoroState): void {
  if (
    stateCache.status === next.status &&
    stateCache.totalSeconds === next.totalSeconds &&
    stateCache.remainingSeconds === next.remainingSeconds &&
    stateCache.soundEnabled === next.soundEnabled
  ) {
    return;
  }
  stateCache = next;
  emitStateChange();
}

function handleSessionCompletion(expectedEndAt: number): void {
  // 通过核对当前存储中的 endAt，降低多标签页并发触发完成提醒的概率
  const stored = readRawSessionFromStorage();
  const isOwner =
    stored !== null &&
    stored.status === 'running' &&
    stored.endAt === expectedEndAt;

  sessionCache = null;
  clearTickTimer();
  writeSessionToStorage(null);
  updateStateCache(computeState(null, Date.now(), soundEnabledCache));

  if (isOwner) {
    if (soundEnabledCache) {
      playPomodoroCompleteSound();
    }
    emitComplete();
  }
}

function syncRunningSession(): void {
  if (!sessionCache || sessionCache.status !== 'running') {
    clearTickTimer();
    return;
  }

  const now = Date.now();
  const remainingMs = sessionCache.endAt - now;
  if (remainingMs <= 0) {
    handleSessionCompletion(sessionCache.endAt);
    return;
  }

  updateStateCache(computeState(sessionCache, now, soundEnabledCache));

  // 对齐下一秒跳变点，确保倒计时显示平滑精准
  const delayMs = ((remainingMs - 1) % 1000) + 1;
  clearTickTimer();
  if (typeof window !== 'undefined') {
    tickTimerId = window.setTimeout(() => {
      syncRunningSession();
    }, delayMs);
  }
}

function ensureLifecycleListeners(): void {
  if (lifecycleAttached || typeof window === 'undefined') {
    return;
  }
  lifecycleAttached = true;

  window.addEventListener('storage', (event: StorageEvent) => {
    if (event.key === SOUND_STORAGE_KEY) {
      soundEnabledCache = readSoundEnabledFromStorage();
      updateStateCache(computeState(sessionCache, Date.now(), soundEnabledCache));
      return;
    }
    if (event.key !== STORAGE_KEY) {
      return;
    }
    const next = readRawSessionFromStorage();
    if (next && next.status === 'running' && next.endAt <= Date.now()) {
      sessionCache = null;
      clearTickTimer();
      updateStateCache(computeState(null, Date.now(), soundEnabledCache));
      return;
    }
    sessionCache = next;
    updateStateCache(computeState(sessionCache, Date.now(), soundEnabledCache));
    if (sessionCache?.status === 'running') {
      syncRunningSession();
    } else {
      clearTickTimer();
    }
  });

  document.addEventListener('visibilitychange', () => {
    if (document.visibilityState === 'visible') {
      syncRunningSession();
    }
  });
}

function subscribe(listener: () => void): () => void {
  ensureLifecycleListeners();
  stateListeners.add(listener);
  if (sessionCache?.status === 'running') {
    syncRunningSession();
  }
  return () => {
    stateListeners.delete(listener);
    if (stateListeners.size === 0) {
      clearTickTimer();
    }
  };
}

function getSnapshot(): PomodoroState {
  return stateCache;
}

export function startPomodoro(
  minutes: number = DEFAULT_POMODORO_MINUTES,
): boolean {
  const normalized = Math.floor(minutes);
  if (
    !Number.isFinite(normalized) ||
    normalized < MIN_POMODORO_MINUTES ||
    normalized > MAX_POMODORO_MINUTES
  ) {
    return false;
  }

  if (soundEnabledCache) {
    unlockPomodoroAudio();
  }

  const totalSeconds = normalized * 60;
  const now = Date.now();
  const nextSession: PomodoroSession = {
    status: 'running',
    totalSeconds,
    endAt: now + totalSeconds * 1000,
  };

  sessionCache = nextSession;
  writeSessionToStorage(nextSession);
  updateStateCache(computeState(nextSession, now, soundEnabledCache));
  syncRunningSession();
  emitStart();
  return true;
}

function pausePomodoro(): void {
  if (!sessionCache || sessionCache.status !== 'running') {
    return;
  }
  const now = Date.now();
  const remainingSeconds = Math.max(
    1,
    Math.ceil((sessionCache.endAt - now) / 1000),
  );
  const pausedSession: PomodoroSession = {
    status: 'paused',
    totalSeconds: sessionCache.totalSeconds,
    remainingSeconds: Math.min(remainingSeconds, sessionCache.totalSeconds),
  };

  sessionCache = pausedSession;
  clearTickTimer();
  writeSessionToStorage(pausedSession);
  updateStateCache(computeState(pausedSession, now, soundEnabledCache));
}

function resumePomodoro(): void {
  if (!sessionCache || sessionCache.status !== 'paused') {
    return;
  }
  if (soundEnabledCache) {
    unlockPomodoroAudio();
  }
  const now = Date.now();
  const runningSession: PomodoroSession = {
    status: 'running',
    totalSeconds: sessionCache.totalSeconds,
    endAt: now + sessionCache.remainingSeconds * 1000,
  };

  sessionCache = runningSession;
  writeSessionToStorage(runningSession);
  updateStateCache(computeState(runningSession, now, soundEnabledCache));
  syncRunningSession();
}

export function togglePomodoroPause(): void {
  if (!sessionCache) {
    return;
  }
  if (sessionCache.status === 'running') {
    pausePomodoro();
  } else {
    resumePomodoro();
  }
}

export function resetPomodoro(): void {
  if (!sessionCache) {
    return;
  }
  if (soundEnabledCache) {
    unlockPomodoroAudio();
  }
  const now = Date.now();
  const totalSeconds = sessionCache.totalSeconds;

  if (sessionCache.status === 'running') {
    const restarted: PomodoroSession = {
      status: 'running',
      totalSeconds,
      endAt: now + totalSeconds * 1000,
    };
    sessionCache = restarted;
    writeSessionToStorage(restarted);
    updateStateCache(computeState(restarted, now, soundEnabledCache));
    syncRunningSession();
    return;
  }

  const resetPaused: PomodoroSession = {
    status: 'paused',
    totalSeconds,
    remainingSeconds: totalSeconds,
  };
  sessionCache = resetPaused;
  clearTickTimer();
  writeSessionToStorage(resetPaused);
  updateStateCache(computeState(resetPaused, now, soundEnabledCache));
}

export function cancelPomodoro(): void {
  if (!sessionCache) {
    return;
  }
  sessionCache = null;
  clearTickTimer();
  writeSessionToStorage(null);
  updateStateCache(computeState(null, Date.now(), soundEnabledCache));
}

export function togglePomodoroSound(): boolean {
  const nextEnabled = !soundEnabledCache;
  soundEnabledCache = nextEnabled;
  writeSoundEnabledToStorage(nextEnabled);
  updateStateCache(computeState(sessionCache, Date.now(), soundEnabledCache));
  if (nextEnabled) {
    unlockPomodoroAudio();
    playPomodoroPreviewSound();
  }
  return nextEnabled;
}

export function onPomodoroStart(listener: () => void): () => void {
  startListeners.add(listener);
  return () => {
    startListeners.delete(listener);
  };
}

export function onPomodoroComplete(listener: () => void): () => void {
  completeListeners.add(listener);
  return () => {
    completeListeners.delete(listener);
  };
}

export function usePomodoro(): PomodoroState {
  return useSyncExternalStore(subscribe, getSnapshot, getSnapshot);
}
