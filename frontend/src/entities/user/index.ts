export type { User } from './model/types';
export { fetchCurrentUser } from './api/userApi';
export {
  userReducer,
  setCurrentUser,
  clearCurrentUser,
  selectCurrentUser,
} from './model/userSlice';
export { UserAvatar, type UserAvatarProps } from './ui/UserAvatar';
