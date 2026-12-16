import { ApiError, apiClient, isApiError } from '@/shared/api';
import { isAuthProvider } from '@/shared/config';
import type { User, UserWeReadBinding } from '../model/types';

interface CurrentUserResponsePayload {
  user?: unknown;
}

interface WeReadBindingResponsePayload {
  weread?: unknown;
}

const UNBOUND_WEREAD_BINDING: UserWeReadBinding = {
  bound: false,
};

function parseWeReadBinding(raw: unknown): UserWeReadBinding {
  if (typeof raw !== 'object' || raw === null) {
    return UNBOUND_WEREAD_BINDING;
  }

  const record = raw as Record<string, unknown>;
  if (record.bound !== true) {
    return UNBOUND_WEREAD_BINDING;
  }

  const keyMask =
    typeof record.keyMask === 'string' ? record.keyMask.trim() : '';
  const rawUpdatedAt =
    typeof record.updatedAt === 'string' ? record.updatedAt.trim() : '';
  const updatedAt =
    rawUpdatedAt && Number.isFinite(Date.parse(rawUpdatedAt))
      ? rawUpdatedAt
      : undefined;

  return {
    bound: true,
    keyMask: keyMask || undefined,
    updatedAt,
  };
}

function parseUserPayload(raw: unknown): User {
  if (typeof raw !== 'object' || raw === null || !('user' in raw)) {
    throw new ApiError(
      '服务端返回的用户数据格式无效',
      502,
      'USER_INVALID_RESPONSE',
    );
  }

  const candidate = (raw as CurrentUserResponsePayload).user;

  if (typeof candidate !== 'object' || candidate === null) {
    throw new ApiError(
      '服务端未返回有效用户信息',
      502,
      'USER_INVALID_RESPONSE',
    );
  }

  const record = candidate as Record<string, unknown>;
  const id = typeof record.id === 'string' ? record.id.trim() : '';
  const name = typeof record.name === 'string' ? record.name.trim() : '';
  const provider = record.provider;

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
    weread: parseWeReadBinding(record.weread),
  };

  if (typeof record.avatarUrl === 'string' && record.avatarUrl.trim()) {
    user.avatarUrl = record.avatarUrl.trim();
  }
  if (typeof record.email === 'string' && record.email.trim()) {
    user.email = record.email.trim();
  }

  return user;
}

function parseWeReadResponsePayload(raw: unknown): UserWeReadBinding {
  if (typeof raw !== 'object' || raw === null || !('weread' in raw)) {
    throw new ApiError(
      '服务端返回的微信读书绑定数据格式无效',
      502,
      'USER_INVALID_RESPONSE',
    );
  }

  const candidate = (raw as WeReadBindingResponsePayload).weread;
  if (
    typeof candidate !== 'object' ||
    candidate === null ||
    typeof (candidate as Record<string, unknown>).bound !== 'boolean'
  ) {
    throw new ApiError(
      '服务端未返回有效的微信读书绑定状态',
      502,
      'USER_INVALID_RESPONSE',
    );
  }

  return parseWeReadBinding(candidate);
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
