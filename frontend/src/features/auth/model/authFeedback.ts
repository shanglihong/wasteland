import type { FeedbackTone } from '@/shared/ui';

export const AUTH_ERROR_QUERY_PARAM = 'auth_error';

const AUTH_CALLBACK_ERROR_MESSAGES: Readonly<Record<string, string>> = {
  AUTH_CANCELLED: '飞书授权未完成，请重新扫码登录',
  AUTH_STATE_INVALID: '登录校验状态已失效或不匹配，请重新扫码登录',
  AUTH_INVALID_PARAMS: '缺少必要的登录回调参数，请重新扫码登录',
  AUTH_INVALID_CODE: '授权码无效或已过期，请重新扫码登录',
  AUTH_PROVIDER_ERROR: '飞书认证服务暂时异常，请稍后重试',
  AUTH_USER_DISABLED: '当前账号已被禁用，请联系管理员',
  INTERNAL_ERROR: '登录处理失败，请稍后重试',
};

const DEFAULT_AUTH_CALLBACK_ERROR_MESSAGE = '飞书登录失败，请重新扫码登录';

export interface AuthFeedbackNotice {
  id: number;
  message: string;
  tone: FeedbackTone;
}

let nextFeedbackId = 1;

export function createAuthFeedbackNotice(
  message: string,
  tone: FeedbackTone = 'info',
): AuthFeedbackNotice {
  const id = nextFeedbackId++;
  return {
    id,
    message,
    tone,
  };
}

export function readAuthFeedbackFromSearch(
  search: string,
): AuthFeedbackNotice | null {
  const params = new URLSearchParams(search);
  const errorCode = params.get(AUTH_ERROR_QUERY_PARAM)?.trim();
  if (!errorCode) {
    return null;
  }

  const message =
    AUTH_CALLBACK_ERROR_MESSAGES[errorCode] ??
    DEFAULT_AUTH_CALLBACK_ERROR_MESSAGE;
  return createAuthFeedbackNotice(message, 'error');
}
