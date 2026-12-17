import { createSlice, type PayloadAction } from '@reduxjs/toolkit';
import {
  DEFAULT_QUICK_LINKS,
  DEFAULT_SEARCH_ENGINES,
  type QuickLinkItem,
  type SearchEngine,
} from '@/shared/config';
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
    setCurrentUserQuickLinks(
      state,
      action: PayloadAction<QuickLinkItem[] | undefined>,
    ): User | null {
      if (!state) {
        return state;
      }
      const nextPreferences = { ...state.preferences };
      if (action.payload === undefined) {
        delete nextPreferences.quickLinks;
      } else {
        nextPreferences.quickLinks = action.payload;
      }
      return {
        ...state,
        preferences: nextPreferences,
      };
    },
    setCurrentUserSearchEngines(
      state,
      action: PayloadAction<SearchEngine[] | undefined>,
    ): User | null {
      if (!state) {
        return state;
      }
      const nextPreferences = { ...state.preferences };
      if (action.payload === undefined) {
        delete nextPreferences.searchEngines;
      } else {
        nextPreferences.searchEngines = action.payload;
      }
      return {
        ...state,
        preferences: nextPreferences,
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
  setCurrentUserQuickLinks,
  setCurrentUserSearchEngines,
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

export const selectUserQuickLinks = (
  state: UserStateSlice,
): QuickLinkItem[] | undefined => state.user?.preferences.quickLinks;

export const selectHasCustomQuickLinks = (state: UserStateSlice): boolean =>
  state.user?.preferences.quickLinks !== undefined;

export const selectEffectiveQuickLinks = (
  state: UserStateSlice,
): readonly QuickLinkItem[] =>
  state.user?.preferences.quickLinks ?? DEFAULT_QUICK_LINKS;

export const selectUserSearchEngines = (
  state: UserStateSlice,
): SearchEngine[] | undefined => state.user?.preferences.searchEngines;

export const selectHasCustomSearchEngines = (state: UserStateSlice): boolean =>
  Boolean(
    state.user?.preferences.searchEngines &&
      state.user.preferences.searchEngines.length > 0,
  );

export const selectEffectiveSearchEngines = (
  state: UserStateSlice,
): readonly SearchEngine[] => {
  const custom = state.user?.preferences.searchEngines;
  return custom && custom.length > 0 ? custom : DEFAULT_SEARCH_ENGINES;
};
