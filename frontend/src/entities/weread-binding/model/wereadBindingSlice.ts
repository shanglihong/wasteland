import { createSlice, type PayloadAction } from '@reduxjs/toolkit';
import type { WeReadBindingState } from './types';

interface WeReadBindingStateSlice {
  wereadBinding: WeReadBindingState;
}

const initialState: WeReadBindingState = {
  bound: false,
};

const wereadBindingSlice = createSlice({
  name: 'wereadBinding',
  initialState,
  reducers: {
    setWeReadBinding(
      _state,
      action: PayloadAction<WeReadBindingState>,
    ): WeReadBindingState {
      return action.payload;
    },
    clearWeReadBinding(): WeReadBindingState {
      return initialState;
    },
  },
});

export const { setWeReadBinding, clearWeReadBinding } =
  wereadBindingSlice.actions;
export const wereadBindingReducer = wereadBindingSlice.reducer;

export const selectWeReadBinding = (
  state: WeReadBindingStateSlice,
): WeReadBindingState => state.wereadBinding;

export const selectIsWeReadBound = (state: WeReadBindingStateSlice): boolean =>
  state.wereadBinding.bound;
