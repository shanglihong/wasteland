export type AuthStatus = 'guest' | 'authenticated';

export interface UserProfile {
  id: string;
  nickname: string;
  subtitle: string;
  initials: string;
  avatarUrl?: string;
}

export type UserSession =
  | { status: 'guest'; user: null }
  | { status: 'authenticated'; user: UserProfile };
