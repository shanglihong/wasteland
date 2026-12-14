const MINUTE_MS = 60 * 1000;
const HOUR_MS = 60 * MINUTE_MS;
const DAY_MS = 24 * HOUR_MS;
const WEEK_MS = 7 * DAY_MS;

function parseTimestamp(isoString?: string): number | null {
  if (!isoString) {
    return null;
  }
  const timestamp = Date.parse(isoString);
  return Number.isFinite(timestamp) ? timestamp : null;
}

function padTwo(value: number): string {
  return String(value).padStart(2, '0');
}

/**
 * 将条目发布时间（RFC3339）格式化为简洁的中文相对时间；无有效时间返回 undefined。
 */
export function formatRelativeTime(
  isoString?: string,
  nowMs: number = Date.now(),
): string | undefined {
  const timestamp = parseTimestamp(isoString);
  if (timestamp === null) {
    return undefined;
  }

  const diffMs = Math.max(0, nowMs - timestamp);
  if (diffMs < MINUTE_MS) {
    return '刚刚';
  }
  if (diffMs < HOUR_MS) {
    return `${Math.floor(diffMs / MINUTE_MS)} 分钟前`;
  }
  if (diffMs < DAY_MS) {
    return `${Math.floor(diffMs / HOUR_MS)} 小时前`;
  }
  if (diffMs < WEEK_MS) {
    return `${Math.floor(diffMs / DAY_MS)} 天前`;
  }

  const date = new Date(timestamp);
  return `${padTwo(date.getMonth() + 1)}-${padTwo(date.getDate())}`;
}

/**
 * 将快照更新时间（RFC3339）格式化为底部状态栏文案。
 */
export function formatSnapshotUpdatedAt(
  isoString?: string,
  nowMs: number = Date.now(),
): string {
  const timestamp = parseTimestamp(isoString);
  if (timestamp === null) {
    return '等待更新';
  }

  const diffMs = Math.max(0, nowMs - timestamp);
  if (diffMs < MINUTE_MS) {
    return '刚刚更新';
  }
  if (diffMs < HOUR_MS) {
    return `${Math.floor(diffMs / MINUTE_MS)} 分钟前更新`;
  }

  const date = new Date(timestamp);
  const nowDate = new Date(nowMs);
  const isSameDay =
    date.getFullYear() === nowDate.getFullYear() &&
    date.getMonth() === nowDate.getMonth() &&
    date.getDate() === nowDate.getDate();

  const timePart = `${padTwo(date.getHours())}:${padTwo(date.getMinutes())}`;
  if (isSameDay) {
    return `${timePart} 更新`;
  }
  return `${padTwo(date.getMonth() + 1)}-${padTwo(date.getDate())} ${timePart} 更新`;
}
