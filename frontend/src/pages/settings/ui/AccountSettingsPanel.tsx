import React from 'react';
import { useNavigate } from 'react-router-dom';
import { getAuthProviderLabel } from '@/shared/config';
import { toast } from '@/shared/ui';
import { UserAvatar, type User } from '@/entities/user';
import { useAuthActions } from '@/features/auth';
import './AccountSettingsPanel.css';

export interface AccountSettingsPanelProps {
  user: User;
}

export const AccountSettingsPanel: React.FC<AccountSettingsPanelProps> = ({
  user,
}) => {
  const navigate = useNavigate();
  const { signOut, isSigningOut } = useAuthActions();

  const providerLabel = getAuthProviderLabel(user.provider);

  const handleSignOut = async () => {
    if (isSigningOut) {
      return;
    }
    const { remoteCleared } = await signOut();
    if (!remoteCleared) {
      toast.info('已清除本地登录状态，服务端会话注销未确认');
    }
    navigate('/', { replace: true });
  };

  return (
    <div className="account-settings-card">
      <div className="account-profile-identity">
        <UserAvatar user={user} size="lg" />
        <div className="account-profile-meta">
          <div className="account-profile-name-row">
            <span className="account-profile-name" title={user.name}>
              {user.name}
            </span>
            <span className="account-profile-provider">{providerLabel}</span>
          </div>
          {user.email && (
            <span className="account-profile-email" title={user.email}>
              {user.email}
            </span>
          )}
        </div>
      </div>

      <button
        type="button"
        className="account-signout-btn"
        onClick={handleSignOut}
        disabled={isSigningOut}
      >
        {isSigningOut ? '退出中...' : '退出登录'}
      </button>
    </div>
  );
};
