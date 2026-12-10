import { getAuthProviderLabel } from '@/shared/config';
import type { AuthIdentity, User } from '../model/types';

export function getUserInitials(name: string): string {
  const trimmed = name.trim();
  if (!trimmed) {
    return '?';
  }
  const [firstChar] = Array.from(trimmed);
  return firstChar ? firstChar.toUpperCase() : '?';
}

export function getUserAccountSummary(
  user: User,
  identity: AuthIdentity,
): string {
  if (user.email && user.email.trim().length > 0) {
    return user.email.trim();
  }
  return `${getAuthProviderLabel(identity.provider)}账号`;
}
