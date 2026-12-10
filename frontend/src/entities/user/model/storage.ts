import type { UserProfile, UserSession } from './types';

const STORAGE_KEY = 'wasteland:user-session';

export const GUEST_SESSION: UserSession = {
  status: 'guest',
  user: null,
};

function isNonEmptyString(value: unknown): value is string {
  return typeof value === 'string' && value.trim().length > 0;
}

function sanitizeUserProfile(value: unknown): UserProfile | null {
  if (typeof value !== 'object' || value === null) {
    return null;
  }
  const candidate = value as Record<string, unknown>;
  if (
    !isNonEmptyString(candidate.id) ||
    !isNonEmptyString(candidate.nickname) ||
    typeof candidate.subtitle !== 'string' ||
    !isNonEmptyString(candidate.initials)
  ) {
    return null;
  }

  const profile: UserProfile = {
    id: candidate.id,
    nickname: candidate.nickname,
    subtitle: candidate.subtitle,
    initials: candidate.initials,
  };

  if (candidate.avatarUrl !== undefined) {
    if (typeof candidate.avatarUrl !== 'string') {
      return null;
    }
    if (candidate.avatarUrl.trim().length > 0) {
      profile.avatarUrl = candidate.avatarUrl;
    }
  }

  return profile;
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
      const user = sanitizeUserProfile(
        (parsed as Record<string, unknown>).user,
      );
      if (user) {
        return { status: 'authenticated', user };
      }
    }
  } catch {
    // 隐私模式或存储数据损坏时回退至游客态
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
