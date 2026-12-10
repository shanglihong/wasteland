import { useCallback } from 'react';
import { useDispatch } from 'react-redux';
import {
  GUEST_SESSION,
  MOCK_USER,
  clearUserSession,
  saveUserSession,
  setAuthenticatedUser,
  type UserProfile,
} from '@/entities/user';

export function useAuthActions() {
  const dispatch = useDispatch();

  const signInMock = useCallback(
    (profile: UserProfile = MOCK_USER) => {
      dispatch(setAuthenticatedUser(profile));
      saveUserSession({ status: 'authenticated', user: profile });
    },
    [dispatch],
  );

  const signOut = useCallback(() => {
    dispatch(clearUserSession());
    saveUserSession(GUEST_SESSION);
  }, [dispatch]);

  return {
    signInMock,
    signOut,
  };
}
