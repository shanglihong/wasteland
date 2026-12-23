export const DEFAULT_POMODORO_MINUTES = 25;
export const MIN_POMODORO_MINUTES = 1;
export const MAX_POMODORO_MINUTES = 180;

const MINUTES_PATTERN = /^(\d{1,3})\s*(?:m|min|mins|分|分钟)?$/i;

export function parsePomodoroMinutes(raw: string): number | null {
  const trimmed = raw.trim();
  if (!trimmed) {
    return null;
  }
  const match = trimmed.match(MINUTES_PATTERN);
  if (!match) {
    return null;
  }
  const minutes = Number.parseInt(match[1], 10);
  if (
    !Number.isFinite(minutes) ||
    minutes < MIN_POMODORO_MINUTES ||
    minutes > MAX_POMODORO_MINUTES
  ) {
    return null;
  }
  return minutes;
}

export function formatCountdown(totalSeconds: number): string {
  const safeSeconds = Math.max(0, Math.floor(totalSeconds));
  const minutes = Math.floor(safeSeconds / 60);
  const seconds = safeSeconds % 60;
  return `${String(minutes).padStart(2, '0')}:${String(seconds).padStart(2, '0')}`;
}
