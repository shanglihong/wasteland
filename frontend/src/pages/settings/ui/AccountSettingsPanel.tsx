import React, { useEffect, useRef, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { getAuthProviderLabel } from '@/shared/config';
import { UserAvatar, type User } from '@/entities/user';
import { useAuthActions } from '@/features/auth';
import './AccountSettingsPanel.css';

export interface AccountSettingsPanelProps {
  user: User;
}

const COPY_FEEDBACK_DURATION_MS = 2000;

export const AccountSettingsPanel: React.FC<AccountSettingsPanelProps> = ({
  user,
}) => {
  const navigate = useNavigate();
  const { signOut, isSigningOut } = useAuthActions();

  const [copiedId, setCopiedId] = useState(false);
  const copyTimerRef = useRef<number | null>(null);
  const isMountedRef = useRef(true);

  useEffect(() => {
    isMountedRef.current = true;
    return () => {
      isMountedRef.current = false;
      if (copyTimerRef.current !== null) {
        window.clearTimeout(copyTimerRef.current);
      }
    };
  }, []);

  const providerLabel = getAuthProviderLabel(user.provider);

  const handleCopyUserId = async () => {
    if (!navigator.clipboard?.writeText) {
      return;
    }
    try {
      await navigator.clipboard.writeText(user.id);
      if (!isMountedRef.current) {
        return;
      }
      setCopiedId(true);
      if (copyTimerRef.current !== null) {
        window.clearTimeout(copyTimerRef.current);
      }
      copyTimerRef.current = window.setTimeout(() => {
        setCopiedId(false);
        copyTimerRef.current = null;
      }, COPY_FEEDBACK_DURATION_MS);
    } catch {
      // 非安全上下文或剪贴板权限受限时静默忽略
    }
  };

  const handleSignOut = async () => {
    if (isSigningOut) {
      return;
    }
    await signOut();
    navigate('/', { replace: true });
  };

  return (
    <div className="account-settings">
      <div className="account-settings-card">
        <div className="account-profile-header">
          <UserAvatar
            user={user}
            size="md"
            className="account-profile-avatar"
          />
          <div className="account-profile-meta">
            <div className="account-profile-name-row">
              <span className="account-profile-name" title={user.name}>
                {user.name}
              </span>
              <span className="account-profile-provider">{providerLabel}</span>
            </div>
            <p className="account-profile-sub">
              已通过{providerLabel}账号授权登录
            </p>
          </div>
        </div>

        <dl className="account-detail-list">
          <div className="account-detail-row">
            <dt className="account-detail-term">昵称</dt>
            <dd className="account-detail-value">{user.name}</dd>
          </div>

          <div className="account-detail-row">
            <dt className="account-detail-term">登录方式</dt>
            <dd className="account-detail-value">{providerLabel}</dd>
          </div>

          <div className="account-detail-row">
            <dt className="account-detail-term">联系邮箱</dt>
            <dd
              className={`account-detail-value${user.email ? '' : ' is-muted'}`}
            >
              {user.email || '未提供'}
            </dd>
          </div>

          <div className="account-detail-row">
            <dt className="account-detail-term">用户 ID</dt>
            <dd className="account-detail-value account-detail-value--id">
              <span className="account-id-text" title={user.id}>
                {user.id}
              </span>
              <button
                type="button"
                className={`account-copy-btn${copiedId ? ' is-copied' : ''}`}
                onClick={handleCopyUserId}
                aria-label="复制用户 ID"
              >
                {copiedId ? '已复制' : '复制'}
              </button>
            </dd>
          </div>
        </dl>
      </div>

      <div className="account-settings-card account-session-card">
        <div className="account-session-info">
          <h3 className="account-session-title">退出登录</h3>
          <p className="account-session-desc">
            结束当前浏览器的登录会话并返回首页，下次可重新扫码登录。
          </p>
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
    </div>
  );
};
