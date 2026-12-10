import { useEffect, useRef, useState } from 'react';
import { useDispatch } from 'react-redux';
import {
  FEISHU_CALLBACK_PATH,
  resolveFeishuRedirectUri,
  verifyAndConsumeFeishuOAuthState,
} from '@/entities/qr';
import { setCurrentUser, type User } from '@/entities/user';
import { AuthApiError, exchangeLarkCallback } from '../api/authApi';

export type LarkCallbackViewState =
  | { status: 'processing' }
  | { status: 'error'; title: string; message: string };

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
      // 错误由回调状态消费者处理，此处仅避免未捕获拒绝告警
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

export function useLarkCallback(
  search: string,
  onSuccess: () => void,
): LarkCallbackViewState {
  const dispatch = useDispatch();
  const onSuccessRef = useRef(onSuccess);
  onSuccessRef.current = onSuccess;

  const [viewState, setViewState] = useState<LarkCallbackViewState>({
    status: 'processing',
  });

  useEffect(() => {
    let cancelled = false;
    const params = new URLSearchParams(search);

    const providerError = params.get('error')?.trim();
    if (providerError) {
      const description = params.get('error_description')?.trim();
      setViewState({
        status: 'error',
        title: '飞书授权未完成',
        message:
          description ||
          `飞书返回授权取消或异常（${providerError}），请返回首页重新扫码登录`,
      });
      return;
    }

    const code = params.get('code')?.trim() || '';
    const state = params.get('state')?.trim() || '';

    if (!code) {
      setViewState({
        status: 'error',
        title: '缺少飞书授权码',
        message: '回调地址中未包含有效的授权码 code，请返回首页重新扫码登录',
      });
      return;
    }

    setViewState({ status: 'processing' });

    runLarkCallbackOnce(code, state)
      .then((user) => {
        if (cancelled) {
          return;
        }
        dispatch(setCurrentUser(user));
        onSuccessRef.current();
      })
      .catch((error: unknown) => {
        if (cancelled) {
          return;
        }
        const message =
          error instanceof Error && error.message
            ? error.message
            : '登录验证失败，请返回首页重新扫码登录';
        setViewState({
          status: 'error',
          title: '飞书登录失败',
          message,
        });
      });

    return () => {
      cancelled = true;
    };
  }, [dispatch, search]);

  return viewState;
}
