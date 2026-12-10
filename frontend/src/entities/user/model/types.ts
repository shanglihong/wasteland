import type { AuthProvider } from '@/shared/config';

export interface User {
  id: string;
  name: string;
  provider: AuthProvider;
  avatarUrl?: string;
  email?: string;
}
