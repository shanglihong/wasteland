import { isAuthProvider } from '@/shared/config';
import type { User } from '@/entities/user';

const AUTH_REQUEST_TIMEOUT_MS = 10_000;
const CALLBACK_DEDUP_TTL_MS = 5_000;

export interface LarkCallbackRequest {
  code: string;
  state: string;
  redirectUri: string;
}

interface AuthErrorPayload {
  code?: unknown;
  message?: unknown;
}

interface AuthUserResponsePayload {
  user?: unknown;
}

export class AuthApiError extends Error {
  readonly status: number;
  readonly code: string;

  constructor(message: string, status: number, code = 'AUTH_REQUEST_FAILED') {
    super(message);
    this.name = 'AuthApiError';
    this.status = status;
    this.code = code;
  }
}

const inFlightLarkCallbacks = new Map<string, Promise<User>>();

function parseUserPayload(raw: unknown): User {
  if (typeof raw !== 'object' || raw === null || !('user' in raw)) {
    throw new AuthApiError('服务端返回的用户数据格式无效', 502, 'AUTH_INVALID_RESPONSE');
  }

  const candidate = (raw as AuthUserResponsePayload).user;

  if (typeof candidate !== 'object' || candidate === null) {
    throw new AuthApiError('服务端未返回有效用户信息', 502, 'AUTH_INVALID_RESPONSE');
  }

  const record = candidate as Record<string, unknown>;
  const id = typeof record.id === 'string' ? record.id.trim() : '';
  const name = typeof record.name === 'string' ? record.name.trim() : '';
  const provider = record.provider;

  if (!id || !name || !isAuthProvider(provider)) {
    throw new AuthApiError('服务端返回的用户信息不完整', 502, 'AUTH_INVALID_RESPONSE');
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

async function readErrorPayload(response: Response): Promise<{
  code: string;
  message: string;
}> {
  try {
    const data = (await response.json()) as AuthErrorPayload;
    const code =
      typeof data.code === 'string' && data.code.trim()
        ? data.code.trim()
        : `HTTP_${response.status}`;
    const message =
      typeof data.message === 'string' && data.message.trim()
        ? data.message.trim()
        : `请求失败（HTTP ${response.status}）`;
    return { code, message };
  } catch {
    return {
      code: `HTTP_${response.status}`,
      message: `请求失败（HTTP ${response.status}）`,
    };
  }
}

async function fetchWithTimeout(
  input: string,
  init: RequestInit,
  externalSignal?: AbortSignal,
): Promise<Response> {
  const controller = new AbortController();
  const timeoutId = window.setTimeout(
    () => controller.abort(),
    AUTH_REQUEST_TIMEOUT_MS,
  );

  const handleExternalAbort = () => controller.abort();
  if (externalSignal) {
    if (externalSignal.aborted) {
      window.clearTimeout(timeoutId);
      throw new DOMException('Aborted', 'AbortError');
    }
    externalSignal.addEventListener('abort', handleExternalAbort, { once: true });
  }

  try {
    return await fetch(input, {
      ...init,
      credentials: 'include',
      signal: controller.signal,
    });
  } catch (error) {
    if (error instanceof DOMException && error.name === 'AbortError') {
      if (externalSignal?.aborted) {
        throw error;
      }
      throw new AuthApiError('登录服务响应超时，请稍后重试', 408, 'AUTH_TIMEOUT');
    }
    throw new AuthApiError(
      '无法连接登录服务，请检查网络或后端服务状态',
      0,
      'AUTH_NETWORK_ERROR',
    );
  } finally {
    window.clearTimeout(timeoutId);
    externalSignal?.removeEventListener('abort', handleExternalAbort);
  }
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
    const response = await fetchWithTimeout('/api/auth/lark/callback', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify(payload),
    });

    if (!response.ok) {
      const { code, message } = await readErrorPayload(response);
      throw new AuthApiError(message, response.status, code);
    }

    const body: unknown = await response.json();
    return parseUserPayload(body);
  })();

  inFlightLarkCallbacks.set(key, requestPromise);
  requestPromise.finally(() => {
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
  const response = await fetchWithTimeout(
    '/api/auth/me',
    {
      method: 'GET',
      headers: {
        Accept: 'application/json',
      },
    },
    signal,
  );

  if (response.status === 401) {
    return null;
  }

  if (!response.ok) {
    const { code, message } = await readErrorPayload(response);
    throw new AuthApiError(message, response.status, code);
  }

  const body: unknown = await response.json();
  return parseUserPayload(body);
}

export async function logoutSession(): Promise<void> {
  const response = await fetchWithTimeout('/api/auth/logout', {
    method: 'POST',
  });

  if (response.ok || response.status === 401) {
    return;
  }

  const { code, message } = await readErrorPayload(response);
  throw new AuthApiError(message, response.status, code);
}
