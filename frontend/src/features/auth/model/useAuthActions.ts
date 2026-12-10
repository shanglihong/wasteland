import { useCallback } from 'react';
import { useDispatch } from 'react-redux';
import {
  GUEST_SESSION,
  clearUserSession,
  saveUserSession,
} from '@/entities/user';

export function useAuthActions() {
  const dispatch = useDispatch();

  const signOut = useCallback(() => {
    dispatch(clearUserSession());
    saveUserSession(GUEST_SESSION);
  }, [dispatch]);

  return {
    signOut,
  };
}
