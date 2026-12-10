export type { AuthStatus, UserProfile, UserSession } from './model/types';
export { MOCK_USER } from './model/mockUser';
export { GUEST_SESSION, saveUserSession } from './model/storage';
export {
  userReducer,
  setAuthenticatedUser,
  clearUserSession,
  selectUserSession,
} from './model/userSlice';
export { UserAvatar, type UserAvatarProps } from './ui/UserAvatar';
