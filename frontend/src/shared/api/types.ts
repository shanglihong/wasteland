export const API_SUCCESS_CODE = 'OK' as const;

export const API_CLIENT_ERROR_CODES = {
  NETWORK_ERROR: 'NETWORK_ERROR',
  REQUEST_TIMEOUT: 'REQUEST_TIMEOUT',
  INVALID_RESPONSE: 'INVALID_RESPONSE',
} as const;

export interface ApiSuccessResponse<T = unknown> {
  code: typeof API_SUCCESS_CODE;
  data?: T;
}

export interface ApiErrorResponse {
  code: string;
  message: string;
}

export type HttpMethod = 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE';

export interface ApiRequestOptions {
  method?: HttpMethod;
  headers?: HeadersInit;
  json?: unknown;
  body?: BodyInit | null;
  signal?: AbortSignal;
  timeoutMs?: number;
  credentials?: RequestCredentials;
}
