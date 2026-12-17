import { createSlice, type PayloadAction } from '@reduxjs/toolkit';
import {
  DEFAULT_QUICK_LINKS,
  DEFAULT_SEARCH_ENGINES,
  type QuickLinkItem,
  type SearchEngine,
} from '@/shared/config';
import { readCachedPreferences } from '../lib/preferencesCache';
import type { User, UserPreferences, UserWeReadBinding } from './types';

export interface UserSliceState {
  currentUser: User | null;
  cachedPreferences: UserPreferences;
}

interface UserStateRoot {
  user: UserSliceState;
}

const UNBOUND_WEREAD_BINDING: UserWeReadBinding = {
  bound: false,
};

const initialState: UserSliceState = {
  currentUser: null,
  cachedPreferences: readCachedPreferences(),
};

const userSlice = createSlice({
  name: 'user',
  initialState,
  reducers: {
    setCurrentUser(state, action: PayloadAction<User>) {
      state.currentUser = action.payload;
      state.cachedPreferences = { ...action.payload.preferences };
    },
    setCurrentUserWeReadBinding(
      state,
      action: PayloadAction<UserWeReadBinding>,
    ) {
      if (!state.currentUser) {
        return;
      }
      state.currentUser.weread = action.payload;
    },
    setCurrentUserQuickLinks(
      state,
      action: PayloadAction<QuickLinkItem[] | undefined>,
    ) {
      if (!state.currentUser) {
        return;
      }
      if (action.payload === undefined) {
        delete state.currentUser.preferences.quickLinks;
        delete state.cachedPreferences.quickLinks;
      } else {
        state.currentUser.preferences.quickLinks = action.payload;
        state.cachedPreferences.quickLinks = action.payload;
      }
    },
    setCurrentUserSearchEngines(
      state,
      action: PayloadAction<SearchEngine[] | undefined>,
    ) {
      if (!state.currentUser) {
        return;
      }
      if (action.payload === undefined) {
        delete state.currentUser.preferences.searchEngines;
        delete state.cachedPreferences.searchEngines;
      } else {
        state.currentUser.preferences.searchEngines = action.payload;
        state.cachedPreferences.searchEngines = action.payload;
      }
    },
    clearCurrentUser(state) {
      state.currentUser = null;
      state.cachedPreferences = {};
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

export const selectCurrentUser = (state: UserStateRoot): User | null =>
  state.user.currentUser;

export const selectCurrentUserWeReadBinding = (
  state: UserStateRoot,
): UserWeReadBinding => state.user.currentUser?.weread ?? UNBOUND_WEREAD_BINDING;

export const selectIsWeReadBound = (state: UserStateRoot): boolean =>
  Boolean(state.user.currentUser?.weread.bound);

export const selectUserQuickLinks = (
  state: UserStateRoot,
): QuickLinkItem[] | undefined =>
  state.user.currentUser?.preferences.quickLinks;

export const selectHasCustomQuickLinks = (state: UserStateRoot): boolean =>
  state.user.currentUser?.preferences.quickLinks !== undefined;

export const selectEffectiveQuickLinks = (
  state: UserStateRoot,
): readonly QuickLinkItem[] => {
  if (state.user.currentUser) {
    return state.user.currentUser.preferences.quickLinks ?? DEFAULT_QUICK_LINKS;
  }
  return state.user.cachedPreferences.quickLinks ?? DEFAULT_QUICK_LINKS;
};

export const selectUserSearchEngines = (
  state: UserStateRoot,
): SearchEngine[] | undefined =>
  state.user.currentUser?.preferences.searchEngines;

export const selectHasCustomSearchEngines = (state: UserStateRoot): boolean =>
  Boolean(
    state.user.currentUser?.preferences.searchEngines &&
      state.user.currentUser.preferences.searchEngines.length > 0,
  );

export const selectEffectiveSearchEngines = (
  state: UserStateRoot,
): readonly SearchEngine[] => {
  const source = state.user.currentUser
    ? state.user.currentUser.preferences.searchEngines
    : state.user.cachedPreferences.searchEngines;
  return source && source.length > 0 ? source : DEFAULT_SEARCH_ENGINES;
};
