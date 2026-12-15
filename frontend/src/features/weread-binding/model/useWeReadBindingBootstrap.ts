import { useEffect } from 'react';
import { useDispatch, useSelector } from 'react-redux';
import { selectCurrentUser } from '@/entities/user';
import {
  clearWeReadBinding,
  loadLocalWeReadBinding,
  setWeReadBinding,
} from '@/entities/weread-binding';

/**
 * 随登录态变化同步恢复或清理当前用户的微信读书绑定状态。
 */
export function useWeReadBindingBootstrap(): void {
  const dispatch = useDispatch();
  const currentUser = useSelector(selectCurrentUser);
  const userId = currentUser?.id ?? null;

  useEffect(() => {
    if (!userId) {
      dispatch(clearWeReadBinding());
      return;
    }

    const stored = loadLocalWeReadBinding(userId);
    dispatch(setWeReadBinding(stored));
  }, [dispatch, userId]);
}
