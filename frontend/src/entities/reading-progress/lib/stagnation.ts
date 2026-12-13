import type { StagnationInfo } from '../model/types';

const WEREAD_SEARCH_BASE = 'https://weread.qq.com/web/search/books?keyword=';
const GENTLE_REMINDER_DAYS = 3;
const STAGNANT_THRESHOLD_DAYS = 7;

export function buildWeReadContinueUrl(title: string): string {
  return `${WEREAD_SEARCH_BASE}${encodeURIComponent(title.trim())}`;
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
