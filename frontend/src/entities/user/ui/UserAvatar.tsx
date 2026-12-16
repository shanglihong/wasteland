import React, { useEffect, useState } from 'react';
import { getUserInitials } from '../lib/userDisplay';
import type { User } from '../model/types';
import './UserAvatar.css';

export type UserAvatarSize = 'xs' | 'sm' | 'md' | 'lg';

export interface UserAvatarProps {
  user: User | null;
  size?: UserAvatarSize;
  className?: string;
}

export const UserAvatar: React.FC<UserAvatarProps> = ({
  user,
  size = 'md',
  className,
}) => {
  const [imageError, setImageError] = useState(false);

  useEffect(() => {
    setImageError(false);
  }, [user?.avatarUrl]);

  const classes = [
    'user-avatar',
    `user-avatar--${size}`,
    user ? 'is-authenticated' : 'is-unauthenticated',
    className,
  ]
    .filter(Boolean)
    .join(' ');

  if (!user) {
    return (
      <span className={classes} aria-hidden="true">
        <svg
          className="user-avatar-placeholder-icon"
          viewBox="0 0 24 24"
          fill="none"
          aria-hidden="true"
        >
          <circle
            cx="12"
            cy="8.5"
            r="3.4"
            stroke="currentColor"
            strokeWidth="1.6"
          />
          <path
            d="M5.5 19C6.45 16.1 8.95 14.5 12 14.5C15.05 14.5 17.55 16.1 18.5 19"
            stroke="currentColor"
            strokeWidth="1.6"
            strokeLinecap="round"
          />
        </svg>
      </span>
    );
  }

  if (user.avatarUrl && !imageError) {
    return (
      <span className={classes} aria-hidden="true">
        <img
          className="user-avatar-img"
          src={user.avatarUrl}
          alt={user.name}
          referrerPolicy="no-referrer"
          onError={() => setImageError(true)}
        />
      </span>
    );
  }

  return (
    <span className={classes} aria-hidden="true">
      <span className="user-avatar-initials">{getUserInitials(user.name)}</span>
    </span>
  );
};
