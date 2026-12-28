import type { StagnationInfo } from '../model/types';

const MS_PER_DAY = 24 * 60 * 60 * 1000;
const GENTLE_REMINDER_DAYS = 3;
const STAGNANT_THRESHOLD_DAYS = 7;

/**
 * 按用户本地自然日计算最近一次阅读时间（RFC3339）距今的天数差，规避夏令时误差。
 */
function getLocalCalendarDaysSince(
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

function getStagnationInfo(daysSinceLastRead: number): StagnationInfo {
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

/**
 * 结合可选的最近阅读时间返回展示状态；未翻开阅读（缺失 lastReadAt）时返回“尚未开读”。
 */
export function getReadingStagnation(
  lastReadAt: string | undefined,
  nowMs: number = Date.now(),
): StagnationInfo {
  if (!lastReadAt) {
    return {
      level: 'active',
      label: '尚未开读',
      needsNudge: false,
    };
  }
  return getStagnationInfo(getLocalCalendarDaysSince(lastReadAt, nowMs));
}
