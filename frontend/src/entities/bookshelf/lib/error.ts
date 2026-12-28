import { isApiError } from '@/shared/api';
import { BOOKSHELF_ERROR_CODES } from '../model/types';

export type BookshelfApiErrorKind =
  | 'unauthorized'
  | 'unbound'
  | 'key_invalid'
  | 'error';

export interface ResolvedBookshelfApiError {
  kind: BookshelfApiErrorKind;
  message: string;
}

export function resolveBookshelfApiError(
  error: unknown,
  fallbackMessage: string,
): ResolvedBookshelfApiError {
  if (!isApiError(error)) {
    return { kind: 'error', message: fallbackMessage };
  }

  if (error.isUnauthorized()) {
    return {
      kind: 'unauthorized',
      message: error.message || '登录状态已失效，请重新登录',
    };
  }
  if (error.code === BOOKSHELF_ERROR_CODES.WEREAD_UNBOUND) {
    return {
      kind: 'unbound',
      message: error.message || '尚未绑定微信读书账号，请先前往设置完成绑定',
    };
  }
  if (error.code === BOOKSHELF_ERROR_CODES.WEREAD_KEY_INVALID) {
    return {
      kind: 'key_invalid',
      message: error.message || '微信读书密钥已失效，请前往设置重新绑定',
    };
  }
  return {
    kind: 'error',
    message: error.message || fallbackMessage,
  };
}
