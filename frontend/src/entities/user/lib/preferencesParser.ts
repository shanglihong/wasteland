import { isRecord, isSafeHttpUrl, readTrimmedString } from '@/shared/api';
import {
  MAX_QUICK_LINKS,
  MAX_SEARCH_ENGINES,
  SEARCH_QUERY_PLACEHOLDER,
  replaceSearchQueryPlaceholder,
  type QuickLinkItem,
  type SearchEngine,
} from '@/shared/config';
import type { UserPreferences } from '../model/types';

function parseUniqueList<T extends { id: string }>(
  raw: unknown,
  maxItems: number,
  parseItem: (candidate: unknown) => T | null,
): T[] | null {
  if (!Array.isArray(raw)) {
    return null;
  }

  const result: T[] = [];
  const seen = new Set<string>();
  for (const item of raw) {
    if (result.length >= maxItems) {
      break;
    }
    const parsed = parseItem(item);
    if (!parsed || seen.has(parsed.id)) {
      continue;
    }
    seen.add(parsed.id);
    result.push(parsed);
  }
  return result;
}

function parseQuickLinkItem(raw: unknown): QuickLinkItem | null {
  if (!isRecord(raw)) {
    return null;
  }

  const id = readTrimmedString(raw.id);
  const name = readTrimmedString(raw.name);
  const url = readTrimmedString(raw.url);

  if (!id || !name || !isSafeHttpUrl(url)) {
    return null;
  }

  return { id, name, url };
}

function parseSearchEngineItem(raw: unknown): SearchEngine | null {
  if (!isRecord(raw)) {
    return null;
  }

  const id = readTrimmedString(raw.id);
  const name = readTrimmedString(raw.name);
  const searchUrlTemplate = readTrimmedString(raw.searchUrlTemplate);
  const placeholder = readTrimmedString(raw.placeholder);

  if (
    !id ||
    !name ||
    !searchUrlTemplate.includes(SEARCH_QUERY_PLACEHOLDER) ||
    !isSafeHttpUrl(replaceSearchQueryPlaceholder(searchUrlTemplate, 'query'))
  ) {
    return null;
  }

  return { id, name, searchUrlTemplate, placeholder };
}

export function parseQuickLinkList(raw: unknown): QuickLinkItem[] | null {
  return parseUniqueList(raw, MAX_QUICK_LINKS, parseQuickLinkItem);
}

export function parseSearchEngineList(raw: unknown): SearchEngine[] | null {
  return parseUniqueList(raw, MAX_SEARCH_ENGINES, parseSearchEngineItem);
}

export function parseUserPreferences(raw: unknown): UserPreferences {
  if (!isRecord(raw)) {
    return {};
  }

  const preferences: UserPreferences = {};

  if (Array.isArray(raw.quickLinks)) {
    const quickLinks = parseQuickLinkList(raw.quickLinks);
    if (quickLinks !== null) {
      preferences.quickLinks = quickLinks;
    }
  }

  if (Array.isArray(raw.searchEngines)) {
    const searchEngines = parseSearchEngineList(raw.searchEngines);
    if (searchEngines !== null && searchEngines.length > 0) {
      preferences.searchEngines = searchEngines;
    }
  }

  return preferences;
}
