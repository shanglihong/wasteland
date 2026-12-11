import { apiClient, isApiError } from '@/shared/api';
import type { FeishuAuthorizeResult } from '@/entities/qr';

const FEISHU_UNCONFIGURED_ERROR_CODE = 'AUTH_PROVIDER_UNCONFIGURED';

interface FeishuAuthorizeResponsePayload {
  gotoUrl?: unknown;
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
