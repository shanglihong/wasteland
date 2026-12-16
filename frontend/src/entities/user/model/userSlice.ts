import { createSlice, type PayloadAction } from '@reduxjs/toolkit';
import type { User, UserWeReadBinding } from './types';

interface UserStateSlice {
  user: User | null;
}

const UNBOUND_WEREAD_BINDING: UserWeReadBinding = {
  bound: false,
};

const initialState = null as User | null;

const userSlice = createSlice({
  name: 'user',
  initialState,
  reducers: {
    setCurrentUser(_state, action: PayloadAction<User>): User {
      return action.payload;
    },
    setCurrentUserWeReadBinding(
      state,
      action: PayloadAction<UserWeReadBinding>,
    ): User | null {
      if (!state) {
        return state;
      }
      return {
        ...state,
        weread: action.payload,
      };
    },
    clearCurrentUser(): null {
      return null;
    },
  },
});

export const {
  setCurrentUser,
  setCurrentUserWeReadBinding,
  clearCurrentUser,
} = userSlice.actions;
export const userReducer = userSlice.reducer;

export const selectCurrentUser = (state: UserStateSlice): User | null =>
  state.user;

export const selectCurrentUserWeReadBinding = (
  state: UserStateSlice,
): UserWeReadBinding => state.user?.weread ?? UNBOUND_WEREAD_BINDING;

export const selectIsWeReadBound = (state: UserStateSlice): boolean =>
  Boolean(state.user?.weread.bound);
