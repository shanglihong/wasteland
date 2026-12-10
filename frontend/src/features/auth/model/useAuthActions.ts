import { useCallback } from 'react';
import { useDispatch } from 'react-redux';
import { clearCurrentUser } from '@/entities/user';

export function useAuthActions() {
  const dispatch = useDispatch();

  const signOut = useCallback(() => {
    // TODO: 接入后端后先调用 POST /api/auth/logout 销毁服务端 HttpOnly 会话 Cookie
    dispatch(clearCurrentUser());
  }, [dispatch]);

  return {
    signOut,
  };
}
