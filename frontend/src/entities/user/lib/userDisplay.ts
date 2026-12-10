import { getAuthProviderLabel } from '@/shared/config';
import type { User } from '../model/types';

export function getUserInitials(name: string): string {
  const trimmed = name.trim();
  if (!trimmed) {
    return '?';
  }
  const [firstChar] = Array.from(trimmed);
  return firstChar ? firstChar.toUpperCase() : '?';
}

export function getUserAccountSummary(user: User): string {
  if (user.email && user.email.trim().length > 0) {
    return user.email.trim();
  }
  return `${getAuthProviderLabel(user.provider)}账号`;
}
