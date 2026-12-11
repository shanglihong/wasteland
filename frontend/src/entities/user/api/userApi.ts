import { ApiError, apiClient, isApiError } from '@/shared/api';
import { isAuthProvider } from '@/shared/config';
import type { User } from '../model/types';

interface CurrentUserResponsePayload {
  user?: unknown;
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
  };

  if (typeof record.avatarUrl === 'string' && record.avatarUrl.trim()) {
    user.avatarUrl = record.avatarUrl.trim();
  }
  if (typeof record.email === 'string' && record.email.trim()) {
    user.email = record.email.trim();
  }

  return user;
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
