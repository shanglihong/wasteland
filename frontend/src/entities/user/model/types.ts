import type {
  AuthProvider,
  QuickLinkItem,
  SearchEngine,
} from '@/shared/config';

export interface UserWeReadBinding {
  bound: boolean;
  keyMask?: string;
  updatedAt?: string;
}

export interface UserPreferences {
  quickLinks?: QuickLinkItem[];
  searchEngines?: SearchEngine[];
}

export interface User {
  id: string;
  name: string;
  provider: AuthProvider;
  avatarUrl?: string;
  email?: string;
  weread: UserWeReadBinding;
  preferences: UserPreferences;
}
