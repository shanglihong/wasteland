import { configureStore } from '@reduxjs/toolkit';
import {
  userPreferencesCacheMiddleware,
  userReducer,
} from '@/entities/user';

export const store = configureStore({
  reducer: {
    user: userReducer,
  },
  middleware: (getDefaultMiddleware) =>
    getDefaultMiddleware().prepend(userPreferencesCacheMiddleware),
});

export type RootState = ReturnType<typeof store.getState>;
export type AppDispatch = typeof store.dispatch;
