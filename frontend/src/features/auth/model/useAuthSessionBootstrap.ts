import { useEffect, useRef } from 'react';
import { useDispatch, useSelector } from 'react-redux';
import { useLocation } from 'react-router-dom';
import {
  clearCurrentUser,
  fetchCurrentUser,
  selectCurrentUser,
  selectIsSessionReady,
  selectSessionStatus,
  setCurrentUser,
  setSessionStatus,
} from '@/entities/user';

export function useAuthSessionBootstrap(): boolean {
  const dispatch = useDispatch();
  const { pathname } = useLocation();
  const currentUser = useSelector(selectCurrentUser);
  const sessionStatus = useSelector(selectSessionStatus);
  const isSessionReady = useSelector(selectIsSessionReady);

  const sessionStatusRef = useRef(sessionStatus);
  sessionStatusRef.current = sessionStatus;

  useEffect(() => {
    if (currentUser !== null) {
      if (sessionStatusRef.current !== 'ready') {
        dispatch(setSessionStatus('ready'));
      }
      return;
    }

    const currentStatus = sessionStatusRef.current;
    if (currentStatus !== 'idle' && currentStatus !== 'failed') {
      return;
    }

    const controller = new AbortController();
    let settled = false;
    dispatch(setSessionStatus('loading'));

    fetchCurrentUser(controller.signal)
      .then((user) => {
        if (controller.signal.aborted) {
          return;
        }
        settled = true;
        if (user) {
          dispatch(setCurrentUser(user));
        } else {
          dispatch(clearCurrentUser());
        }
      })
      .catch(() => {
        if (controller.signal.aborted) {
          return;
        }
        settled = true;
        // 后端未就绪或网络异常时标记 failed，不阻断页面使用，路由切换时可自然重试
        dispatch(setSessionStatus('failed'));
      });

    return () => {
      controller.abort();
      if (!settled) {
        dispatch(setSessionStatus(currentStatus));
      }
    };
  }, [currentUser, dispatch, pathname]);

  return isSessionReady;
}
