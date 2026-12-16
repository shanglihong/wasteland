import { useCallback, useEffect, useRef, useState } from 'react';
import { useDispatch } from 'react-redux';
import { clearCurrentUser } from '@/entities/user';
import { logoutSession } from '../api/authApi';

export interface SignOutResult {
  remoteCleared: boolean;
}

export function useAuthActions() {
  const dispatch = useDispatch();
  const inFlightSignOutRef = useRef<Promise<SignOutResult> | null>(null);
  const isMountedRef = useRef(true);
  const [isSigningOut, setIsSigningOut] = useState(false);

  useEffect(() => {
    isMountedRef.current = true;
    return () => {
      isMountedRef.current = false;
    };
  }, []);

  const signOut = useCallback((): Promise<SignOutResult> => {
    if (inFlightSignOutRef.current) {
      return inFlightSignOutRef.current;
    }

    setIsSigningOut(true);
    const task = (async (): Promise<SignOutResult> => {
      let remoteCleared = true;
      try {
        await logoutSession();
      } catch {
        remoteCleared = false;
      } finally {
        dispatch(clearCurrentUser());
        inFlightSignOutRef.current = null;
        if (isMountedRef.current) {
          setIsSigningOut(false);
        }
      }
      return { remoteCleared };
    })();

    inFlightSignOutRef.current = task;
    return task;
  }, [dispatch]);

  return {
    signOut,
    isSigningOut,
  };
}
