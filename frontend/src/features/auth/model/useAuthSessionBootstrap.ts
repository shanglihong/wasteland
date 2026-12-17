import { useEffect, useState } from 'react';
import { useDispatch, useSelector } from 'react-redux';
import {
  clearCurrentUser,
  fetchCurrentUser,
  selectCurrentUser,
  setCurrentUser,
} from '@/entities/user';

let hasBootstrappedSession = false;

export function useAuthSessionBootstrap(): boolean {
  const dispatch = useDispatch();
  const currentUser = useSelector(selectCurrentUser);
  const [isReady, setIsReady] = useState(
    () => hasBootstrappedSession || currentUser !== null,
  );

  useEffect(() => {
    if (currentUser !== null) {
      hasBootstrappedSession = true;
      setIsReady(true);
      return;
    }
    if (hasBootstrappedSession) {
      setIsReady(true);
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
        } else {
          dispatch(clearCurrentUser());
        }
        setIsReady(true);
      })
      .catch(() => {
        if (controller.signal.aborted) {
          return;
        }
        // 后端未就绪或网络异常时静默保持未登录态，不阻断页面使用
        hasBootstrappedSession = true;
        setIsReady(true);
      });

    return () => {
      controller.abort();
    };
  }, [currentUser, dispatch]);

  return isReady;
}
