import { useCallback, useEffect, useRef, useState } from 'react';
import { useDispatch, useSelector } from 'react-redux';
import { isApiError } from '@/shared/api';
import {
  bindCurrentUserWeReadKey,
  clearCurrentUser,
  selectCurrentUser,
  selectCurrentUserWeReadBinding,
  setCurrentUserWeReadBinding,
  unbindCurrentUserWeReadKey,
  type UserWeReadBinding,
} from '@/entities/user';
import { validateWeReadKey } from '../lib/keyFormat';

export type BindWeReadKeyResult =
  | {
      ok: true;
      updated: boolean;
    }
  | {
      ok: false;
      source: 'validation' | 'api';
      message: string;
    };

export type UnbindWeReadKeyResult =
  | {
      ok: true;
    }
  | {
      ok: false;
      message: string;
    };

export interface WeReadBindingController {
  binding: UserWeReadBinding;
  isSubmitting: boolean;
  bindKey: (rawKey: string) => Promise<BindWeReadKeyResult>;
  unbindKey: () => Promise<UnbindWeReadKeyResult>;
}

function resolveBindingError(
  error: unknown,
  fallbackMessage: string,
): { unauthorized: boolean; message: string } {
  if (isApiError(error)) {
    if (error.isUnauthorized()) {
      return {
        unauthorized: true,
        message: '登录状态已失效，请重新登录',
      };
    }
    return {
      unauthorized: false,
      message: error.message,
    };
  }
  return {
    unauthorized: false,
    message: fallbackMessage,
  };
}

export function useWeReadBinding(): WeReadBindingController {
  const dispatch = useDispatch();
  const currentUser = useSelector(selectCurrentUser);
  const binding = useSelector(selectCurrentUserWeReadBinding);

  const [isSubmitting, setIsSubmitting] = useState(false);
  const inFlightRef = useRef(false);
  const isMountedRef = useRef(true);

  useEffect(() => {
    isMountedRef.current = true;
    return () => {
      isMountedRef.current = false;
    };
  }, []);

  const bindKey = useCallback(
    async (rawKey: string): Promise<BindWeReadKeyResult> => {
      if (inFlightRef.current) {
        return {
          ok: false,
          source: 'api',
          message: '正在处理中，请稍候',
        };
      }
      if (!currentUser) {
        return {
          ok: false,
          source: 'api',
          message: '请先登录后再配置微信读书密钥',
        };
      }

      const validation = validateWeReadKey(rawKey);
      if (!validation.valid) {
        return {
          ok: false,
          source: 'validation',
          message: validation.message,
        };
      }

      const wasBound = binding.bound;
      inFlightRef.current = true;
      setIsSubmitting(true);

      try {
        const nextBinding = await bindCurrentUserWeReadKey(
          validation.normalizedKey,
        );
        dispatch(setCurrentUserWeReadBinding(nextBinding));
        return {
          ok: true,
          updated: wasBound,
        };
      } catch (error: unknown) {
        const resolved = resolveBindingError(
          error,
          '保存微信读书密钥失败，请稍后重试',
        );
        if (resolved.unauthorized) {
          dispatch(clearCurrentUser());
        }
        return {
          ok: false,
          source: 'api',
          message: resolved.message,
        };
      } finally {
        inFlightRef.current = false;
        if (isMountedRef.current) {
          setIsSubmitting(false);
        }
      }
    },
    [binding.bound, currentUser, dispatch],
  );

  const unbindKey = useCallback(async (): Promise<UnbindWeReadKeyResult> => {
    if (inFlightRef.current) {
      return {
        ok: false,
        message: '正在处理中，请稍候',
      };
    }
    if (!currentUser) {
      return {
        ok: false,
        message: '请先登录后再操作',
      };
    }

    inFlightRef.current = true;
    setIsSubmitting(true);

    try {
      const nextBinding = await unbindCurrentUserWeReadKey();
      dispatch(setCurrentUserWeReadBinding(nextBinding));
      return { ok: true };
    } catch (error: unknown) {
      const resolved = resolveBindingError(
        error,
        '解除微信读书绑定失败，请稍后重试',
      );
      if (resolved.unauthorized) {
        dispatch(clearCurrentUser());
      }
      return {
        ok: false,
        message: resolved.message,
      };
    } finally {
      inFlightRef.current = false;
      if (isMountedRef.current) {
        setIsSubmitting(false);
      }
    }
  }, [currentUser, dispatch]);

  return {
    binding,
    isSubmitting,
    bindKey,
    unbindKey,
  };
}
