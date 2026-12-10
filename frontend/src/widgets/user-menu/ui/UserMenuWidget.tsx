import React, { useCallback, useEffect, useId, useRef, useState } from 'react';
import { useSelector } from 'react-redux';
import { getAuthProviderLabel } from '@/shared/config';
import { FeedbackBubble, type FeedbackTone } from '@/shared/ui';
import {
  UserAvatar,
  getUserAccountSummary,
  selectCurrentUser,
} from '@/entities/user';
import {
  QrLoginPanel,
  createAuthFeedbackNotice,
  useAuthActions,
  type AuthFeedbackNotice,
} from '@/features/auth';
import './UserMenuWidget.css';

export interface UserMenuWidgetProps {
  onManageQuickLinks?: () => void;
  onOpenSettings?: () => void;
  externalFeedback?: AuthFeedbackNotice | null;
}

const INFO_FEEDBACK_DURATION_MS = 2200;
const ERROR_FEEDBACK_DURATION_MS = 5000;

export const UserMenuWidget: React.FC<UserMenuWidgetProps> = ({
  onManageQuickLinks,
  onOpenSettings,
  externalFeedback,
}) => {
  const currentUser = useSelector(selectCurrentUser);
  const { signOut, isSigningOut } = useAuthActions();

  const [panelOpen, setPanelOpen] = useState(false);
  const [feedback, setFeedback] = useState<AuthFeedbackNotice | null>(null);

  const panelId = useId();
  const containerRef = useRef<HTMLDivElement>(null);
  const triggerRef = useRef<HTMLButtonElement>(null);
  const menuRef = useRef<HTMLDivElement>(null);
  const consumedExternalIdRef = useRef<number | null>(null);
  const isMountedRef = useRef(true);

  const isAuthenticated = currentUser !== null;

  const showFeedback = useCallback(
    (message: string, tone: FeedbackTone = 'info') => {
      setFeedback(createAuthFeedbackNotice(message, tone));
    },
    [],
  );

  useEffect(() => {
    isMountedRef.current = true;
    return () => {
      isMountedRef.current = false;
    };
  }, []);

  useEffect(() => {
    if (!externalFeedback) {
      return;
    }
    if (consumedExternalIdRef.current === externalFeedback.id) {
      return;
    }
    consumedExternalIdRef.current = externalFeedback.id;
    setFeedback(externalFeedback);
  }, [externalFeedback]);

  useEffect(() => {
    if (!feedback) {
      return;
    }
    const duration =
      feedback.tone === 'error'
        ? ERROR_FEEDBACK_DURATION_MS
        : INFO_FEEDBACK_DURATION_MS;
    const timerId = window.setTimeout(() => {
      setFeedback(null);
    }, duration);
    return () => {
      window.clearTimeout(timerId);
    };
  }, [feedback]);

  // 仅在浮窗（扫码面板或用户菜单）展开时监听外部点击、Esc 关闭与菜单键盘导航
  useEffect(() => {
    if (!panelOpen) {
      return;
    }

    const handlePointerDown = (event: PointerEvent) => {
      if (
        containerRef.current &&
        !containerRef.current.contains(event.target as Node)
      ) {
        setPanelOpen(false);
      }
    };

    const handleKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        event.preventDefault();
        setPanelOpen(false);
        triggerRef.current?.focus();
        return;
      }

      if (!isAuthenticated) {
        return;
      }

      if (
        event.key !== 'ArrowDown' &&
        event.key !== 'ArrowUp' &&
        event.key !== 'Home' &&
        event.key !== 'End'
      ) {
        return;
      }

      const items = menuRef.current?.querySelectorAll<HTMLButtonElement>(
        '[role="menuitem"]',
      );
      if (!items || items.length === 0) {
        return;
      }

      event.preventDefault();
      const itemList = Array.from(items);

      if (event.key === 'Home') {
        itemList[0]?.focus();
        return;
      }
      if (event.key === 'End') {
        itemList[itemList.length - 1]?.focus();
        return;
      }

      const currentIndex = itemList.indexOf(
        document.activeElement as HTMLButtonElement,
      );
      if (currentIndex === -1) {
        const targetIndex = event.key === 'ArrowDown' ? 0 : itemList.length - 1;
        itemList[targetIndex]?.focus();
        return;
      }

      const nextIndex =
        event.key === 'ArrowDown'
          ? (currentIndex + 1) % itemList.length
          : (currentIndex - 1 + itemList.length) % itemList.length;
      itemList[nextIndex]?.focus();
    };

    document.addEventListener('pointerdown', handlePointerDown);
    document.addEventListener('keydown', handleKeyDown);
    return () => {
      document.removeEventListener('pointerdown', handlePointerDown);
      document.removeEventListener('keydown', handleKeyDown);
    };
  }, [isAuthenticated, panelOpen]);

  const handleTriggerClick = () => {
    const next = !panelOpen;
    setPanelOpen(next);
    if (next) {
      setFeedback(null);
    }
  };

  const handleClosePanel = useCallback(() => {
    setPanelOpen(false);
    triggerRef.current?.focus();
  }, []);

  const handleManageQuickLinks = () => {
    setPanelOpen(false);
    if (onManageQuickLinks) {
      onManageQuickLinks();
      return;
    }
    triggerRef.current?.focus();
    showFeedback('快捷入口管理即将上线');
  };

  const handleOpenSettings = () => {
    setPanelOpen(false);
    if (onOpenSettings) {
      onOpenSettings();
      return;
    }
    triggerRef.current?.focus();
    showFeedback('偏好设置即将上线');
  };

  const handleSignOut = async () => {
    if (isSigningOut) {
      return;
    }
    setPanelOpen(false);
    triggerRef.current?.focus();
    const { remoteCleared } = await signOut();
    if (!isMountedRef.current) {
      return;
    }
    showFeedback(
      remoteCleared
        ? '已退出登录'
        : '已退出当前页面登录态（服务端会话清理失败）',
      remoteCleared ? 'info' : 'error',
    );
  };

  const triggerLabel =
    isAuthenticated && currentUser
      ? `当前用户：${currentUser.name}，点击打开用户菜单`
      : '未登录，点击打开扫码登录浮窗';

  return (
    <div ref={containerRef} className="user-menu-widget">
      <button
        ref={triggerRef}
        type="button"
        className={`user-menu-trigger${panelOpen ? ' is-open' : ''}${isAuthenticated ? ' is-authenticated' : ''}`}
        onClick={handleTriggerClick}
        aria-haspopup={isAuthenticated ? 'menu' : 'dialog'}
        aria-expanded={panelOpen}
        aria-controls={panelOpen ? panelId : undefined}
        aria-label={triggerLabel}
        title={isAuthenticated && currentUser ? currentUser.name : '扫码登录'}
      >
        <UserAvatar user={currentUser} size="md" />
        {isAuthenticated && (
          <span className="user-menu-status-dot" aria-hidden="true" />
        )}
      </button>

      {feedback && (
        <FeedbackBubble
          message={feedback.message}
          tone={feedback.tone}
          className={`user-menu-feedback${feedback.tone === 'error' ? ' user-menu-feedback--top' : ''}`}
          onClose={
            feedback.tone === 'error' ? () => setFeedback(null) : undefined
          }
          closeLabel="关闭异常提示"
        />
      )}

      {panelOpen && !isAuthenticated && (
        <QrLoginPanel id={panelId} onClose={handleClosePanel} />
      )}

      {panelOpen && currentUser && (
        <div
          ref={menuRef}
          id={panelId}
          className="user-menu-panel"
          role="menu"
          aria-label="用户菜单"
        >
          <div className="user-menu-header">
            <UserAvatar user={currentUser} size="sm" />
            <div className="user-menu-identity">
              <div className="user-menu-name-row">
                <span className="user-menu-name">{currentUser.name}</span>
                <span className="user-menu-badge">
                  {getAuthProviderLabel(currentUser.provider)}
                </span>
              </div>
              <div className="user-menu-subtitle">
                {getUserAccountSummary(currentUser)}
              </div>
            </div>
          </div>

          <div className="user-menu-divider" role="separator" />

          <div className="user-menu-group">
            <button
              type="button"
              role="menuitem"
              className="user-menu-item"
              onClick={handleManageQuickLinks}
            >
              <svg
                className="user-menu-item-icon"
                width="16"
                height="16"
                viewBox="0 0 24 24"
                fill="none"
                aria-hidden="true"
              >
                <rect
                  x="3.5"
                  y="3.5"
                  width="7"
                  height="7"
                  rx="1.8"
                  stroke="currentColor"
                  strokeWidth="1.6"
                />
                <rect
                  x="13.5"
                  y="3.5"
                  width="7"
                  height="7"
                  rx="1.8"
                  stroke="currentColor"
                  strokeWidth="1.6"
                />
                <rect
                  x="3.5"
                  y="13.5"
                  width="7"
                  height="7"
                  rx="1.8"
                  stroke="currentColor"
                  strokeWidth="1.6"
                />
                <path
                  d="M17 13.75V20.25M13.75 17H20.25"
                  stroke="currentColor"
                  strokeWidth="1.6"
                  strokeLinecap="round"
                />
              </svg>
              <span className="user-menu-item-label">快捷入口管理</span>
              {!onManageQuickLinks && (
                <span className="user-menu-item-hint">即将上线</span>
              )}
            </button>

            <button
              type="button"
              role="menuitem"
              className="user-menu-item"
              onClick={handleOpenSettings}
            >
              <svg
                className="user-menu-item-icon"
                width="16"
                height="16"
                viewBox="0 0 24 24"
                fill="none"
                aria-hidden="true"
              >
                <path
                  d="M4 7H14M18 7H20M4 17H6M10 17H20"
                  stroke="currentColor"
                  strokeWidth="1.6"
                  strokeLinecap="round"
                />
                <circle
                  cx="16"
                  cy="7"
                  r="2.2"
                  stroke="currentColor"
                  strokeWidth="1.6"
                />
                <circle
                  cx="8"
                  cy="17"
                  r="2.2"
                  stroke="currentColor"
                  strokeWidth="1.6"
                />
              </svg>
              <span className="user-menu-item-label">偏好设置</span>
              {!onOpenSettings && (
                <span className="user-menu-item-hint">即将上线</span>
              )}
            </button>
          </div>

          <div className="user-menu-divider" role="separator" />

          <div className="user-menu-group">
            <button
              type="button"
              role="menuitem"
              className="user-menu-item user-menu-item--danger"
              onClick={handleSignOut}
              disabled={isSigningOut}
            >
              <svg
                className="user-menu-item-icon"
                width="16"
                height="16"
                viewBox="0 0 24 24"
                fill="none"
                aria-hidden="true"
              >
                <path
                  d="M15 4H7.5C6.12 4 5 5.12 5 6.5V17.5C5 18.88 6.12 20 7.5 20H15"
                  stroke="currentColor"
                  strokeWidth="1.6"
                  strokeLinecap="round"
                  strokeLinejoin="round"
                />
                <path
                  d="M11 12H20M20 12L17 9M20 12L17 15"
                  stroke="currentColor"
                  strokeWidth="1.6"
                  strokeLinecap="round"
                  strokeLinejoin="round"
                />
              </svg>
              <span className="user-menu-item-label">退出登录</span>
            </button>
          </div>
        </div>
      )}
    </div>
  );
};
