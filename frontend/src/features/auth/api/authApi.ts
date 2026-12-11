import { ApiError, apiClient, isApiError } from '@/shared/api';
import { isAuthProvider } from '@/shared/config';
import type { User } from '@/entities/user';

const CALLBACK_DEDUP_TTL_MS = 5_000;

export interface LarkCallbackRequest {
  code: string;
  state: string;
  redirectUri: string;
}

interface AuthUserResponsePayload {
  user?: unknown;
}

const inFlightLarkCallbacks = new Map<string, Promise<User>>();

function parseUserPayload(raw: unknown): User {
  if (typeof raw !== 'object' || raw === null || !('user' in raw)) {
    throw new ApiError(
      '服务端返回的用户数据格式无效',
      502,
      'AUTH_INVALID_RESPONSE',
    );
  }

  const candidate = (raw as AuthUserResponsePayload).user;

  if (typeof candidate !== 'object' || candidate === null) {
    throw new ApiError(
      '服务端未返回有效用户信息',
      502,
      'AUTH_INVALID_RESPONSE',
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
      'AUTH_INVALID_RESPONSE',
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

export function exchangeLarkCallback(
  payload: LarkCallbackRequest,
): Promise<User> {
  const key = payload.code.trim();
  const existing = inFlightLarkCallbacks.get(key);
  if (existing) {
    return existing;
  }

  const requestPromise = (async () => {
    const data = await apiClient.post<unknown>(
      '/api/auth/lark/callback',
      payload,
    );
    return parseUserPayload(data);
  })();

  inFlightLarkCallbacks.set(key, requestPromise);
  requestPromise
    .catch(() => {
      // 错误由调用方处理，避免 finally 派生 Promise 触发未捕获拒绝
    })
    .finally(() => {
      window.setTimeout(() => {
        if (inFlightLarkCallbacks.get(key) === requestPromise) {
          inFlightLarkCallbacks.delete(key);
        }
      }, CALLBACK_DEDUP_TTL_MS);
    });

  return requestPromise;
}

export async function fetchCurrentUser(
  signal?: AbortSignal,
): Promise<User | null> {
  try {
    const data = await apiClient.get<unknown>('/api/auth/me', { signal });
    return parseUserPayload(data);
  } catch (error: unknown) {
    if (isApiError(error) && error.isUnauthorized()) {
      return null;
    }
    throw error;
  }
}

export async function logoutSession(): Promise<void> {
  try {
    await apiClient.post<void>('/api/auth/logout');
  } catch (error: unknown) {
    if (isApiError(error) && error.isUnauthorized()) {
      return;
    }
    throw error;
  }
}
