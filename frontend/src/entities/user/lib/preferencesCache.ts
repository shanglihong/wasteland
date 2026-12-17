import { PREFERENCES_CACHE_STORAGE_KEY } from '@/shared/config';
import type { UserPreferences } from '../model/types';
import { parseUserPreferences } from './preferencesParser';

export function readCachedPreferences(): UserPreferences {
  try {
    const raw = window.localStorage.getItem(PREFERENCES_CACHE_STORAGE_KEY);
    if (!raw) {
      return {};
    }
    return parseUserPreferences(JSON.parse(raw));
  } catch {
    return {};
  }
}

export function writeCachedPreferences(preferences: UserPreferences): void {
  try {
    const hasQuickLinks = preferences.quickLinks !== undefined;
    const hasSearchEngines =
      preferences.searchEngines !== undefined &&
      preferences.searchEngines.length > 0;

    if (!hasQuickLinks && !hasSearchEngines) {
      window.localStorage.removeItem(PREFERENCES_CACHE_STORAGE_KEY);
      return;
    }

    const payload: UserPreferences = {};
    if (hasQuickLinks) {
      payload.quickLinks = preferences.quickLinks;
    }
    if (hasSearchEngines) {
      payload.searchEngines = preferences.searchEngines;
    }

    window.localStorage.setItem(
      PREFERENCES_CACHE_STORAGE_KEY,
      JSON.stringify(payload),
    );
  } catch {
    // 忽略隐私模式或存储容量受限异常
  }
}

export function clearCachedPreferences(): void {
  try {
    window.localStorage.removeItem(PREFERENCES_CACHE_STORAGE_KEY);
  } catch {
    // 忽略存储受限异常
  }
}
