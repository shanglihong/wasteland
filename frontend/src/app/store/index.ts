import { configureStore } from '@reduxjs/toolkit';
import { userReducer } from '@/entities/user';
import { wereadBindingReducer } from '@/entities/weread-binding';
import { appReducer } from './appSlice';

export const store = configureStore({
  reducer: {
    app: appReducer,
    user: userReducer,
    wereadBinding: wereadBindingReducer,
  },
});

export type RootState = ReturnType<typeof store.getState>;
export type AppDispatch = typeof store.dispatch;
