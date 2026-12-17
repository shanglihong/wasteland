import { createListenerMiddleware, isAnyOf } from '@reduxjs/toolkit';
import {
  clearCachedPreferences,
  writeCachedPreferences,
} from '../lib/preferencesCache';
import {
  clearCurrentUser,
  setCurrentUser,
  setCurrentUserQuickLinks,
  setCurrentUserSearchEngines,
  type UserSliceState,
} from './userSlice';

interface StateWithUser {
  user: UserSliceState;
}

const listener = createListenerMiddleware();

listener.startListening({
  matcher: isAnyOf(
    setCurrentUser,
    setCurrentUserQuickLinks,
    setCurrentUserSearchEngines,
  ),
  effect: (_action, listenerApi) => {
    const state = listenerApi.getState() as StateWithUser;
    writeCachedPreferences(state.user.cachedPreferences);
  },
});

listener.startListening({
  actionCreator: clearCurrentUser,
  effect: () => {
    clearCachedPreferences();
  },
});

export const userPreferencesCacheMiddleware = listener.middleware;
