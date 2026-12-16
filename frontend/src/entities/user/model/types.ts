import type { AuthProvider } from '@/shared/config';

export interface UserWeReadBinding {
  bound: boolean;
  keyMask?: string;
  updatedAt?: string;
}

export interface User {
  id: string;
  name: string;
  provider: AuthProvider;
  avatarUrl?: string;
  email?: string;
  weread: UserWeReadBinding;
}
