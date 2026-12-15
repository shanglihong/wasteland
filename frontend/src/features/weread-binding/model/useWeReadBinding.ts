import { useCallback } from 'react';
import { useDispatch, useSelector } from 'react-redux';
import { selectCurrentUser } from '@/entities/user';
import {
  clearLocalWeReadBinding,
  clearWeReadBinding,
  maskWeReadKey,
  saveLocalWeReadBinding,
  selectWeReadBinding,
  setWeReadBinding,
  validateWeReadKey,
  type WeReadBindingState,
} from '@/entities/weread-binding';

export type BindWeReadKeyResult =
  | {
      ok: true;
      updated: boolean;
    }
  | {
      ok: false;
      message: string;
    };

export interface WeReadBindingController {
  binding: WeReadBindingState;
  bindKey: (rawKey: string) => BindWeReadKeyResult;
  unbindKey: () => void;
}

export function useWeReadBinding(): WeReadBindingController {
  const dispatch = useDispatch();
  const currentUser = useSelector(selectCurrentUser);
  const binding = useSelector(selectWeReadBinding);

  const bindKey = useCallback(
    (rawKey: string): BindWeReadKeyResult => {
      if (!currentUser) {
        return {
          ok: false,
          message: '请先登录后再配置微信读书密钥',
        };
      }

      const validation = validateWeReadKey(rawKey);
      if (!validation.valid) {
        return {
          ok: false,
          message: validation.message,
        };
      }

      const wasBound = binding.bound;
      const keyMask = maskWeReadKey(validation.normalizedKey);
      const updatedAt = new Date().toISOString();
      const nextState = saveLocalWeReadBinding(
        currentUser.id,
        keyMask,
        updatedAt,
      );
      dispatch(setWeReadBinding(nextState));

      return {
        ok: true,
        updated: wasBound,
      };
    },
    [binding.bound, currentUser, dispatch],
  );

  const unbindKey = useCallback(() => {
    if (currentUser) {
      clearLocalWeReadBinding(currentUser.id);
    }
    dispatch(clearWeReadBinding());
  }, [currentUser, dispatch]);

  return {
    binding,
    bindKey,
    unbindKey,
  };
}
