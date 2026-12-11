import { ApiError } from './error';
import {
  API_CLIENT_ERROR_CODES,
  API_SUCCESS_CODE,
  type ApiRequestOptions,
} from './types';

const DEFAULT_REQUEST_TIMEOUT_MS = 10_000;

interface JsonParseResult {
  ok: boolean;
  empty: boolean;
  value: unknown;
}

interface RawHttpResult {
  ok: boolean;
  status: number;
  rawText: string;
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function readNonEmptyString(value: unknown): string | null {
  if (typeof value !== 'string') {
    return null;
  }
  const trimmed = value.trim();
  return trimmed ? trimmed : null;
}

function parseJsonText(rawText: string): JsonParseResult {
  if (!rawText.trim()) {
    return { ok: true, empty: true, value: undefined };
  }

  try {
    return { ok: true, empty: false, value: JSON.parse(rawText) as unknown };
  } catch {
    return { ok: false, empty: false, value: undefined };
  }
}

function createErrorFromPayload(status: number, raw: unknown): ApiError {
  const fallbackCode = `HTTP_${status}`;
  const fallbackMessage = `请求失败（HTTP ${status}）`;

  if (!isRecord(raw)) {
    return new ApiError(fallbackMessage, status, fallbackCode);
  }

  const code = readNonEmptyString(raw.code) ?? fallbackCode;
  const message = readNonEmptyString(raw.message) ?? fallbackMessage;
  return new ApiError(message, status, code);
}

async function fetchTextWithTimeout(
  url: string,
  init: RequestInit,
  timeoutMs: number,
  externalSignal?: AbortSignal,
): Promise<RawHttpResult> {
  const controller = new AbortController();
  const timeoutId =
    Number.isFinite(timeoutMs) && timeoutMs > 0
      ? globalThis.setTimeout(() => controller.abort(), timeoutMs)
      : undefined;

  const handleExternalAbort = () => controller.abort();
  if (externalSignal) {
    if (externalSignal.aborted) {
      if (timeoutId !== undefined) {
        globalThis.clearTimeout(timeoutId);
      }
      throw new DOMException('Aborted', 'AbortError');
    }
    externalSignal.addEventListener('abort', handleExternalAbort, { once: true });
  }

  try {
    const response = await fetch(url, {
      ...init,
      signal: controller.signal,
    });
    const rawText = response.status === 204 ? '' : await response.text();
    return {
      ok: response.ok,
      status: response.status,
      rawText,
    };
  } catch (error) {
    if (error instanceof DOMException && error.name === 'AbortError') {
      if (externalSignal?.aborted) {
        throw error;
      }
      throw new ApiError(
        '服务响应超时，请稍后重试',
        408,
        API_CLIENT_ERROR_CODES.REQUEST_TIMEOUT,
      );
    }
    throw new ApiError(
      '无法连接服务，请检查网络或后端服务状态',
      0,
      API_CLIENT_ERROR_CODES.NETWORK_ERROR,
    );
  } finally {
    if (timeoutId !== undefined) {
      globalThis.clearTimeout(timeoutId);
    }
    externalSignal?.removeEventListener('abort', handleExternalAbort);
  }
}

export async function requestApi<T = void>(
  url: string,
  options: ApiRequestOptions = {},
): Promise<T> {
  const {
    method = 'GET',
    headers: rawHeaders,
    json,
    body: rawBody,
    signal,
    timeoutMs = DEFAULT_REQUEST_TIMEOUT_MS,
    credentials = 'include',
  } = options;

  const headers = new Headers(rawHeaders);
  if (!headers.has('Accept')) {
    headers.set('Accept', 'application/json');
  }

  let body: BodyInit | null | undefined = rawBody;
  if (json !== undefined) {
    if (!headers.has('Content-Type')) {
      headers.set('Content-Type', 'application/json');
    }
    body = JSON.stringify(json);
  }

  const response = await fetchTextWithTimeout(
    url,
    {
      method,
      headers,
      body,
      credentials,
    },
    timeoutMs,
    signal,
  );

  if (!response.ok) {
    const parsed = parseJsonText(response.rawText);
    throw createErrorFromPayload(
      response.status,
      parsed.ok && !parsed.empty ? parsed.value : undefined,
    );
  }

  if (response.status === 204) {
    return undefined as T;
  }

  const parsed = parseJsonText(response.rawText);
  if (!parsed.ok || parsed.empty || !isRecord(parsed.value)) {
    throw new ApiError(
      '服务端返回的数据格式无效',
      response.status,
      API_CLIENT_ERROR_CODES.INVALID_RESPONSE,
    );
  }

  const code = readNonEmptyString(parsed.value.code);
  if (!code) {
    throw new ApiError(
      '服务端返回的数据格式无效',
      response.status,
      API_CLIENT_ERROR_CODES.INVALID_RESPONSE,
    );
  }

  if (code !== API_SUCCESS_CODE) {
    const message =
      readNonEmptyString(parsed.value.message) ?? `请求失败（${code}）`;
    throw new ApiError(message, response.status, code);
  }

  return parsed.value.data as T;
}

export const apiClient = {
  request: requestApi,
  get<T = unknown>(
    url: string,
    options?: Omit<ApiRequestOptions, 'method' | 'json' | 'body'>,
  ): Promise<T> {
    return requestApi<T>(url, { ...options, method: 'GET' });
  },
  post<T = void>(
    url: string,
    json?: unknown,
    options?: Omit<ApiRequestOptions, 'method' | 'json'>,
  ): Promise<T> {
    return requestApi<T>(url, { ...options, method: 'POST', json });
  },
  put<T = void>(
    url: string,
    json?: unknown,
    options?: Omit<ApiRequestOptions, 'method' | 'json'>,
  ): Promise<T> {
    return requestApi<T>(url, { ...options, method: 'PUT', json });
  },
  patch<T = void>(
    url: string,
    json?: unknown,
    options?: Omit<ApiRequestOptions, 'method' | 'json'>,
  ): Promise<T> {
    return requestApi<T>(url, { ...options, method: 'PATCH', json });
  },
  delete<T = void>(
    url: string,
    options?: Omit<ApiRequestOptions, 'method'>,
  ): Promise<T> {
    return requestApi<T>(url, { ...options, method: 'DELETE' });
  },
};
