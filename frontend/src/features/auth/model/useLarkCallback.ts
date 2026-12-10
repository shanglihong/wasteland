import { useEffect, useRef } from 'react';
import { useDispatch } from 'react-redux';
import {
  FEISHU_CALLBACK_PATH,
  resolveFeishuRedirectUri,
  verifyAndConsumeFeishuOAuthState,
} from '@/entities/qr';
import { setCurrentUser, type User } from '@/entities/user';
import { AuthApiError, exchangeLarkCallback } from '../api/authApi';

export interface UseLarkCallbackOptions {
  search: string;
  onSuccess: () => void;
  onError: (message: string) => void;
}

const CALLBACK_CACHE_TTL_MS = 5_000;
const handledCallbacks = new Map<string, Promise<User>>();

function runLarkCallbackOnce(code: string, state: string): Promise<User> {
  const cacheKey = `${code}:${state}`;
  const existing = handledCallbacks.get(cacheKey);
  if (existing) {
    return existing;
  }

  const stateResult = verifyAndConsumeFeishuOAuthState(state);
  const promise: Promise<User> = stateResult.ok
    ? exchangeLarkCallback({
        code,
        state,
        redirectUri:
          stateResult.redirectUri ||
          resolveFeishuRedirectUri() ||
          `${window.location.origin}${FEISHU_CALLBACK_PATH}`,
      })
    : Promise.reject(
        new AuthApiError(stateResult.message, 400, 'AUTH_STATE_INVALID'),
      );

  handledCallbacks.set(cacheKey, promise);
  promise
    .catch(() => {
      // 错误由回调消费者处理，此处仅避免未捕获拒绝告警
    })
    .finally(() => {
      window.setTimeout(() => {
        if (handledCallbacks.get(cacheKey) === promise) {
          handledCallbacks.delete(cacheKey);
        }
      }, CALLBACK_CACHE_TTL_MS);
    });

  return promise;
}

export function useLarkCallback({
  search,
  onSuccess,
  onError,
}: UseLarkCallbackOptions): void {
  const dispatch = useDispatch();
  const callbacksRef = useRef({ onSuccess, onError });
  callbacksRef.current = { onSuccess, onError };

  useEffect(() => {
    let cancelled = false;
    const params = new URLSearchParams(search);

    const providerError = params.get('error')?.trim();
    if (providerError) {
      const description = params.get('error_description')?.trim();
      callbacksRef.current.onError(
        description || `飞书授权未完成（${providerError}），请重新扫码登录`,
      );
      return;
    }

    const code = params.get('code')?.trim() || '';
    const state = params.get('state')?.trim() || '';

    if (!code) {
      callbacksRef.current.onError('缺少飞书授权码，请重新扫码登录');
      return;
    }

    runLarkCallbackOnce(code, state)
      .then((user) => {
        if (cancelled) {
          return;
        }
        dispatch(setCurrentUser(user));
        callbacksRef.current.onSuccess();
      })
      .catch((error: unknown) => {
        if (cancelled) {
          return;
        }
        const message =
          error instanceof Error && error.message
            ? error.message
            : '飞书登录失败，请重新扫码登录';
        callbacksRef.current.onError(message);
      });

    return () => {
      cancelled = true;
    };
  }, [dispatch, search]);
}
