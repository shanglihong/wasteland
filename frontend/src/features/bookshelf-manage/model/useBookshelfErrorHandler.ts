import { useCallback } from 'react';
import { useDispatch } from 'react-redux';
import {
  resolveBookshelfApiError,
  type ResolvedBookshelfApiError,
} from '@/entities/bookshelf';
import {
  clearCurrentUser,
  setCurrentUserWeReadBinding,
} from '@/entities/user';

/**
 * 统一解析书架/微信读书相关接口错误，并在 401 / 未绑定微信读书时同步全局用户状态。
 */
export function useBookshelfErrorHandler() {
  const dispatch = useDispatch();

  return useCallback(
    (error: unknown, fallbackMessage: string): ResolvedBookshelfApiError => {
      const resolved = resolveBookshelfApiError(error, fallbackMessage);
      if (resolved.kind === 'unauthorized') {
        dispatch(clearCurrentUser());
      } else if (resolved.kind === 'unbound') {
        dispatch(setCurrentUserWeReadBinding({ bound: false }));
      }
      return resolved;
    },
    [dispatch],
  );
}
