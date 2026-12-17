import {
  ApiError,
  apiClient,
  isApiError,
  isRecord,
  isSafeHttpUrl,
  isValidIsoTimestamp,
  readTrimmedString,
} from '@/shared/api';
import {
  SEARCH_QUERY_PLACEHOLDER,
  isAuthProvider,
  replaceSearchQueryPlaceholder,
  type QuickLinkItem,
  type SearchEngine,
} from '@/shared/config';
import type { User, UserPreferences, UserWeReadBinding } from '../model/types';

const UNBOUND_WEREAD_BINDING: UserWeReadBinding = {
  bound: false,
};

function parseWeReadBinding(raw: unknown): UserWeReadBinding {
  if (!isRecord(raw) || raw.bound !== true) {
    return UNBOUND_WEREAD_BINDING;
  }

  const keyMask = readTrimmedString(raw.keyMask);
  const rawUpdatedAt = readTrimmedString(raw.updatedAt);

  return {
    bound: true,
    keyMask: keyMask || undefined,
    updatedAt: isValidIsoTimestamp(rawUpdatedAt) ? rawUpdatedAt : undefined,
  };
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

function parseQuickLinkList(raw: unknown): QuickLinkItem[] | null {
  if (!Array.isArray(raw)) {
    return null;
  }

  const result: QuickLinkItem[] = [];
  const seen = new Set<string>();
  for (const item of raw) {
    const parsed = parseQuickLinkItem(item);
    if (!parsed || seen.has(parsed.id)) {
      continue;
    }
    seen.add(parsed.id);
    result.push(parsed);
  }
  return result;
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

  return {
    id,
    name,
    searchUrlTemplate,
    placeholder,
  };
}

function parseSearchEngineList(raw: unknown): SearchEngine[] | null {
  if (!Array.isArray(raw)) {
    return null;
  }

  const result: SearchEngine[] = [];
  const seen = new Set<string>();
  for (const item of raw) {
    const parsed = parseSearchEngineItem(item);
    if (!parsed || seen.has(parsed.id)) {
      continue;
    }
    seen.add(parsed.id);
    result.push(parsed);
  }
  return result;
}

function parseUserPreferences(raw: unknown): UserPreferences {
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

function parseUserPayload(raw: unknown): User {
  if (!isRecord(raw) || !('user' in raw)) {
    throw new ApiError(
      '服务端返回的用户数据格式无效',
      502,
      'USER_INVALID_RESPONSE',
    );
  }

  const candidate = raw.user;
  if (!isRecord(candidate)) {
    throw new ApiError(
      '服务端未返回有效用户信息',
      502,
      'USER_INVALID_RESPONSE',
    );
  }

  const id = readTrimmedString(candidate.id);
  const name = readTrimmedString(candidate.name);
  const provider = candidate.provider;

  if (!id || !name || !isAuthProvider(provider)) {
    throw new ApiError(
      '服务端返回的用户信息不完整',
      502,
      'USER_INVALID_RESPONSE',
    );
  }

  const user: User = {
    id,
    name,
    provider,
    weread: parseWeReadBinding(candidate.weread),
    preferences: parseUserPreferences(candidate.preferences),
  };

  const avatarUrl = readTrimmedString(candidate.avatarUrl);
  if (avatarUrl) {
    user.avatarUrl = avatarUrl;
  }
  const email = readTrimmedString(candidate.email);
  if (email) {
    user.email = email;
  }

  return user;
}

function parseWeReadResponsePayload(raw: unknown): UserWeReadBinding {
  if (!isRecord(raw) || !('weread' in raw)) {
    throw new ApiError(
      '服务端返回的微信读书绑定数据格式无效',
      502,
      'USER_INVALID_RESPONSE',
    );
  }

  const candidate = raw.weread;
  if (!isRecord(candidate) || typeof candidate.bound !== 'boolean') {
    throw new ApiError(
      '服务端未返回有效的微信读书绑定状态',
      502,
      'USER_INVALID_RESPONSE',
    );
  }

  return parseWeReadBinding(candidate);
}

function parseQuickLinksResponsePayload(raw: unknown): QuickLinkItem[] {
  if (!isRecord(raw) || !('quickLinks' in raw)) {
    throw new ApiError(
      '服务端返回的快捷入口数据格式无效',
      502,
      'USER_INVALID_RESPONSE',
    );
  }

  const parsed = parseQuickLinkList(raw.quickLinks);
  if (parsed === null) {
    throw new ApiError(
      '服务端未返回有效的快捷入口列表',
      502,
      'USER_INVALID_RESPONSE',
    );
  }

  return parsed;
}

function parseSearchEnginesResponsePayload(raw: unknown): SearchEngine[] {
  if (!isRecord(raw) || !('searchEngines' in raw)) {
    throw new ApiError(
      '服务端返回的搜索引擎数据格式无效',
      502,
      'USER_INVALID_RESPONSE',
    );
  }

  const parsed = parseSearchEngineList(raw.searchEngines);
  if (parsed === null || parsed.length === 0) {
    throw new ApiError(
      '服务端未返回有效的搜索引擎列表',
      502,
      'USER_INVALID_RESPONSE',
    );
  }

  return parsed;
}

export async function fetchCurrentUser(
  signal?: AbortSignal,
): Promise<User | null> {
  try {
    const data = await apiClient.get<unknown>('/api/users/me', { signal });
    return parseUserPayload(data);
  } catch (error: unknown) {
    if (isApiError(error) && error.isUnauthorized()) {
      return null;
    }
    throw error;
  }
}

export async function bindCurrentUserWeReadKey(
  apiKey: string,
  signal?: AbortSignal,
): Promise<UserWeReadBinding> {
  const data = await apiClient.put<unknown>(
    '/api/users/me/weread',
    { apiKey },
    { signal },
  );
  return parseWeReadResponsePayload(data);
}

export async function unbindCurrentUserWeReadKey(
  signal?: AbortSignal,
): Promise<UserWeReadBinding> {
  const data = await apiClient.delete<unknown>('/api/users/me/weread', {
    signal,
  });
  return parseWeReadResponsePayload(data);
}

export async function updateCurrentUserQuickLinks(
  items: readonly QuickLinkItem[],
  signal?: AbortSignal,
): Promise<QuickLinkItem[]> {
  const data = await apiClient.put<unknown>(
    '/api/users/me/quick-links',
    { items },
    { signal },
  );
  return parseQuickLinksResponsePayload(data);
}

export async function resetCurrentUserQuickLinks(
  signal?: AbortSignal,
): Promise<void> {
  await apiClient.delete<unknown>('/api/users/me/quick-links', { signal });
}

export async function updateCurrentUserSearchEngines(
  items: readonly SearchEngine[],
  signal?: AbortSignal,
): Promise<SearchEngine[]> {
  const data = await apiClient.put<unknown>(
    '/api/users/me/search-engines',
    {
      items: items.map((item) => ({
        id: item.id,
        name: item.name,
        searchUrlTemplate: item.searchUrlTemplate,
        ...(item.placeholder.trim()
          ? { placeholder: item.placeholder.trim() }
          : {}),
      })),
    },
    { signal },
  );
  return parseSearchEnginesResponsePayload(data);
}

export async function resetCurrentUserSearchEngines(
  signal?: AbortSignal,
): Promise<void> {
  await apiClient.delete<unknown>('/api/users/me/search-engines', { signal });
}
