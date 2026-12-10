import { isAuthProvider } from '@/shared/config';
import type { AuthIdentity, User, UserSession } from './types';

const STORAGE_KEY = 'wasteland:user-session';

export const GUEST_SESSION: UserSession = {
  status: 'guest',
  user: null,
  identity: null,
};

function isNonEmptyString(value: unknown): value is string {
  return typeof value === 'string' && value.trim().length > 0;
}

function readOptionalString(value: unknown): string | undefined | null {
  if (value === undefined) {
    return undefined;
  }
  if (typeof value !== 'string') {
    return null;
  }
  const trimmed = value.trim();
  return trimmed.length > 0 ? trimmed : undefined;
}

function isSafeAvatarUrl(url: string): boolean {
  if (url.startsWith('/') && !url.startsWith('//')) {
    return true;
  }
  try {
    const parsed = new URL(url);
    return parsed.protocol === 'https:' || parsed.protocol === 'http:';
  } catch {
    return false;
  }
}

function sanitizeUser(value: unknown): User | null {
  if (typeof value !== 'object' || value === null) {
    return null;
  }
  const candidate = value as Record<string, unknown>;
  if (!isNonEmptyString(candidate.id) || !isNonEmptyString(candidate.name)) {
    return null;
  }

  const avatarUrl = readOptionalString(candidate.avatarUrl);
  const email = readOptionalString(candidate.email);
  if (avatarUrl === null || email === null) {
    return null;
  }
  if (avatarUrl !== undefined && !isSafeAvatarUrl(avatarUrl)) {
    return null;
  }

  const user: User = {
    id: candidate.id.trim(),
    name: candidate.name.trim(),
  };

  if (avatarUrl !== undefined) {
    user.avatarUrl = avatarUrl;
  }
  if (email !== undefined) {
    user.email = email;
  }

  return user;
}

function sanitizeAuthIdentity(value: unknown): AuthIdentity | null {
  if (typeof value !== 'object' || value === null) {
    return null;
  }
  const candidate = value as Record<string, unknown>;
  if (
    !isAuthProvider(candidate.provider) ||
    !isNonEmptyString(candidate.openId)
  ) {
    return null;
  }

  const unionId = readOptionalString(candidate.unionId);
  if (unionId === null) {
    return null;
  }

  if (candidate.provider === 'feishu') {
    const tenantKey = readOptionalString(candidate.tenantKey);
    if (tenantKey === null) {
      return null;
    }
    return {
      provider: 'feishu',
      openId: candidate.openId.trim(),
      ...(unionId !== undefined ? { unionId } : {}),
      ...(tenantKey !== undefined ? { tenantKey } : {}),
    };
  }

  return {
    provider: 'wechat',
    openId: candidate.openId.trim(),
    ...(unionId !== undefined ? { unionId } : {}),
  };
}

function safeRemoveStoredSession(): void {
  try {
    window.localStorage.removeItem(STORAGE_KEY);
  } catch {
    // 忽略隐私模式或受限存储清理异常
  }
}

export function loadStoredUserSession(): UserSession {
  try {
    const raw = window.localStorage.getItem(STORAGE_KEY);
    if (!raw) {
      return GUEST_SESSION;
    }
    const parsed: unknown = JSON.parse(raw);
    if (
      typeof parsed === 'object' &&
      parsed !== null &&
      (parsed as Record<string, unknown>).status === 'authenticated'
    ) {
      const record = parsed as Record<string, unknown>;
      const user = sanitizeUser(record.user);
      const identity = sanitizeAuthIdentity(record.identity);
      if (user && identity) {
        return { status: 'authenticated', user, identity };
      }
    }
    safeRemoveStoredSession();
  } catch {
    safeRemoveStoredSession();
  }
  return GUEST_SESSION;
}

export function saveUserSession(session: UserSession): void {
  try {
    if (session.status === 'guest') {
      window.localStorage.removeItem(STORAGE_KEY);
      return;
    }
    window.localStorage.setItem(STORAGE_KEY, JSON.stringify(session));
  } catch {
    // 忽略本地存储写入异常
  }
}
