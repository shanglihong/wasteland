import type { StagnationInfo } from '../model/types';

const MS_PER_DAY = 24 * 60 * 60 * 1000;
const GENTLE_REMINDER_DAYS = 3;
const STAGNANT_THRESHOLD_DAYS = 7;

/**
 * 按用户本地自然日计算最近一次阅读时间（RFC3339）距今的天数差，规避夏令时误差。
 */
export function getLocalCalendarDaysSince(
  lastReadAt: string,
  nowMs: number = Date.now(),
): number {
  const timestamp = Date.parse(lastReadAt);
  if (!Number.isFinite(timestamp) || !Number.isFinite(nowMs)) {
    return 0;
  }

  const readDate = new Date(timestamp);
  const nowDate = new Date(nowMs);
  const readDayUtc = Date.UTC(
    readDate.getFullYear(),
    readDate.getMonth(),
    readDate.getDate(),
  );
  const nowDayUtc = Date.UTC(
    nowDate.getFullYear(),
    nowDate.getMonth(),
    nowDate.getDate(),
  );

  return Math.max(0, Math.round((nowDayUtc - readDayUtc) / MS_PER_DAY));
}

export function getStagnationInfo(daysSinceLastRead: number): StagnationInfo {
  const safeDays = Math.max(0, Math.floor(daysSinceLastRead));

  if (safeDays === 0) {
    return {
      level: 'active',
      label: '今天',
      needsNudge: false,
    };
  }

  if (safeDays === 1) {
    return {
      level: 'active',
      label: '昨天',
      needsNudge: false,
    };
  }

  if (safeDays < GENTLE_REMINDER_DAYS) {
    return {
      level: 'active',
      label: `${safeDays} 天前`,
      needsNudge: false,
    };
  }

  if (safeDays < STAGNANT_THRESHOLD_DAYS) {
    return {
      level: 'gentle',
      label: `${safeDays} 天未读`,
      needsNudge: false,
    };
  }

  return {
    level: 'stagnant',
    label: `搁置 ${safeDays} 天`,
    needsNudge: true,
  };
}
