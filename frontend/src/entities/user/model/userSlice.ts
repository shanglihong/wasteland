import { createSlice, type PayloadAction } from '@reduxjs/toolkit';
import { GUEST_SESSION, loadStoredUserSession } from './storage';
import type { AuthenticatedSessionPayload, UserSession } from './types';

interface UserStateSlice {
  user: UserSession;
}

const initialState: UserSession = loadStoredUserSession();

const userSlice = createSlice({
  name: 'user',
  initialState,
  reducers: {
    setAuthenticatedSession(
      _state,
      action: PayloadAction<AuthenticatedSessionPayload>,
    ) {
      return {
        status: 'authenticated',
        user: action.payload.user,
        identity: action.payload.identity,
      };
    },
    clearUserSession() {
      return GUEST_SESSION;
    },
  },
});

export const { setAuthenticatedSession, clearUserSession } = userSlice.actions;
export const userReducer = userSlice.reducer;

export const selectUserSession = (state: UserStateSlice): UserSession =>
  state.user;
