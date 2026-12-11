import { ApiError, apiClient, isApiError } from '@/shared/api';
import { isAuthProvider } from '@/shared/config';
import type { FeishuAuthorizeResult } from '@/entities/qr';
import type { User } from '@/entities/user';

const FEISHU_UNCONFIGURED_ERROR_CODE = 'AUTH_PROVIDER_UNCONFIGURED';

interface AuthUserResponsePayload {
  user?: unknown;
}

interface FeishuAuthorizeResponsePayload {
  gotoUrl?: unknown;
}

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

export async function requestFeishuAuthorize(
  signal?: AbortSignal,
): Promise<FeishuAuthorizeResult> {
  try {
    const data = await apiClient.post<unknown>(
      '/api/auth/lark/authorize',
      undefined,
      { signal },
    );

    const rawGotoUrl =
      typeof data === 'object' && data !== null && 'gotoUrl' in data
        ? (data as FeishuAuthorizeResponsePayload).gotoUrl
        : null;
    const gotoUrl = typeof rawGotoUrl === 'string' ? rawGotoUrl.trim() : '';

    if (!gotoUrl) {
      return {
        ok: false,
        reason: 'error',
        message: '服务端返回的飞书授权地址无效，请稍后重试',
      };
    }

    return { ok: true, gotoUrl };
  } catch (error: unknown) {
    if (error instanceof DOMException && error.name === 'AbortError') {
      throw error;
    }
    if (isApiError(error) && error.code === FEISHU_UNCONFIGURED_ERROR_CODE) {
      return { ok: false, reason: 'unconfigured' };
    }
    return {
      ok: false,
      reason: 'error',
      message:
        error instanceof Error && error.message
          ? error.message
          : '飞书二维码初始化失败，请重试',
    };
  }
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
