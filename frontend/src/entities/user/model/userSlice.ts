import { createSlice, type PayloadAction } from '@reduxjs/toolkit';
import { GUEST_SESSION, loadStoredUserSession } from './storage';
import type { UserProfile, UserSession } from './types';

interface UserStateSlice {
  user: UserSession;
}

const initialState: UserSession = loadStoredUserSession();

const userSlice = createSlice({
  name: 'user',
  initialState,
  reducers: {
    setAuthenticatedUser(_state, action: PayloadAction<UserProfile>) {
      return {
        status: 'authenticated',
        user: action.payload,
      };
    },
    clearUserSession() {
      return GUEST_SESSION;
    },
  },
});

export const { setAuthenticatedUser, clearUserSession } = userSlice.actions;
export const userReducer = userSlice.reducer;

export const selectUserSession = (state: UserStateSlice): UserSession =>
  state.user;
