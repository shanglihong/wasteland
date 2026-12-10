import { createSlice, type PayloadAction } from '@reduxjs/toolkit';
import type { User } from './types';

interface UserStateSlice {
  user: User | null;
}

const initialState = null as User | null;

const userSlice = createSlice({
  name: 'user',
  initialState,
  reducers: {
    setCurrentUser(_state, action: PayloadAction<User>): User {
      return action.payload;
    },
    clearCurrentUser(): null {
      return null;
    },
  },
});

export const { setCurrentUser, clearCurrentUser } = userSlice.actions;
export const userReducer = userSlice.reducer;

export const selectCurrentUser = (state: UserStateSlice): User | null =>
  state.user;
