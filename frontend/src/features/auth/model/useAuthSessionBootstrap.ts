import { useEffect } from 'react';
import { useDispatch, useSelector } from 'react-redux';
import { selectCurrentUser, setCurrentUser } from '@/entities/user';
import { fetchCurrentUser } from '../api/authApi';

let hasBootstrappedSession = false;

export function useAuthSessionBootstrap(): void {
  const dispatch = useDispatch();
  const currentUser = useSelector(selectCurrentUser);

  useEffect(() => {
    if (currentUser !== null) {
      hasBootstrappedSession = true;
      return;
    }
    if (hasBootstrappedSession) {
      return;
    }

    const controller = new AbortController();

    fetchCurrentUser(controller.signal)
      .then((user) => {
        if (controller.signal.aborted) {
          return;
        }
        hasBootstrappedSession = true;
        if (user) {
          dispatch(setCurrentUser(user));
        }
      })
      .catch(() => {
        // 后端未就绪或网络异常时静默保持未登录态，不阻断首页使用
      });

    return () => {
      controller.abort();
    };
  }, [currentUser, dispatch]);
}
