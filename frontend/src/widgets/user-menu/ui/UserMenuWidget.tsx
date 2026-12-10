import React, { useEffect, useId, useRef, useState } from 'react';
import { useSelector } from 'react-redux';
import { UserAvatar, selectUserSession } from '@/entities/user';
import { useAuthActions } from '@/features/auth';
import './UserMenuWidget.css';

export interface UserMenuWidgetProps {
  onManageQuickLinks?: () => void;
  onOpenSettings?: () => void;
}

const FEEDBACK_DURATION_MS = 2200;

export const UserMenuWidget: React.FC<UserMenuWidgetProps> = ({
  onManageQuickLinks,
  onOpenSettings,
}) => {
  const session = useSelector(selectUserSession);
  const { signInMock, signOut } = useAuthActions();

  const [menuOpen, setMenuOpen] = useState(false);
  const [feedback, setFeedback] = useState<string | null>(null);

  const menuId = useId();
  const containerRef = useRef<HTMLDivElement>(null);
  const triggerRef = useRef<HTMLButtonElement>(null);
  const menuRef = useRef<HTMLDivElement>(null);
  const feedbackTimerRef = useRef<number | null>(null);

  const isAuthenticated = session.status === 'authenticated';
  const currentUser = session.user;

  const showFeedback = (message: string) => {
    if (feedbackTimerRef.current !== null) {
      window.clearTimeout(feedbackTimerRef.current);
    }
    setFeedback(message);
    feedbackTimerRef.current = window.setTimeout(() => {
      setFeedback(null);
      feedbackTimerRef.current = null;
    }, FEEDBACK_DURATION_MS);
  };

  useEffect(() => {
    return () => {
      if (feedbackTimerRef.current !== null) {
        window.clearTimeout(feedbackTimerRef.current);
      }
    };
  }, []);

  // 仅在菜单展开时监听外部点击、Esc 关闭与方向键/Home/End 导航
  useEffect(() => {
    if (!menuOpen) {
      return;
    }

    const handlePointerDown = (event: PointerEvent) => {
      if (
        containerRef.current &&
        !containerRef.current.contains(event.target as Node)
      ) {
        setMenuOpen(false);
      }
    };

    const handleKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        event.preventDefault();
        setMenuOpen(false);
        triggerRef.current?.focus();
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
  }, [menuOpen]);

  const handleToggleMenu = () => {
    setMenuOpen((prev) => !prev);
  };

  const handleManageQuickLinks = () => {
    setMenuOpen(false);
    if (onManageQuickLinks) {
      onManageQuickLinks();
      return;
    }
    triggerRef.current?.focus();
    showFeedback('快捷入口管理即将上线');
  };

  const handleOpenSettings = () => {
    setMenuOpen(false);
    if (onOpenSettings) {
      onOpenSettings();
      return;
    }
    triggerRef.current?.focus();
    showFeedback('偏好设置即将上线');
  };

  const handleAuthAction = () => {
    setMenuOpen(false);
    triggerRef.current?.focus();
    if (isAuthenticated) {
      signOut();
      showFeedback('已退出登录');
    } else {
      signInMock();
      showFeedback('已切换至本地模拟账号');
    }
  };

  const triggerLabel = currentUser
    ? `当前用户：${currentUser.nickname}，点击打开用户菜单`
    : '未登录，点击打开用户菜单';

  return (
    <div ref={containerRef} className="user-menu-widget">
      <button
        ref={triggerRef}
        type="button"
        className={`user-menu-trigger${menuOpen ? ' is-open' : ''}${isAuthenticated ? ' is-authenticated' : ''}`}
        onClick={handleToggleMenu}
        aria-haspopup="menu"
        aria-expanded={menuOpen}
        aria-controls={menuId}
        aria-label={triggerLabel}
        title={currentUser ? currentUser.nickname : '用户菜单'}
      >
        <UserAvatar user={currentUser} size="md" />
        {isAuthenticated && (
          <span className="user-menu-status-dot" aria-hidden="true" />
        )}
      </button>

      {feedback && (
        <div
          className="user-menu-feedback"
          role="status"
          aria-live="polite"
        >
          <span className="user-menu-feedback-dot" aria-hidden="true" />
          <span>{feedback}</span>
        </div>
      )}

      {menuOpen && (
        <div
          ref={menuRef}
          id={menuId}
          className="user-menu-panel"
          role="menu"
          aria-label="用户菜单"
        >
          <div className="user-menu-header">
            <UserAvatar user={currentUser} size="sm" />
            <div className="user-menu-identity">
              <div className="user-menu-name-row">
                <span className="user-menu-name">
                  {currentUser ? currentUser.nickname : '未登录'}
                </span>
                <span
                  className={`user-menu-badge${isAuthenticated ? ' is-authenticated' : ''}`}
                >
                  {isAuthenticated ? '本地' : '游客'}
                </span>
              </div>
              <div className="user-menu-subtitle">
                {currentUser ? currentUser.subtitle : '登录体验完整个人空间'}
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
              className={`user-menu-item ${isAuthenticated ? 'user-menu-item--danger' : 'user-menu-item--primary'}`}
              onClick={handleAuthAction}
            >
              {isAuthenticated ? (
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
              ) : (
                <svg
                  className="user-menu-item-icon"
                  width="16"
                  height="16"
                  viewBox="0 0 24 24"
                  fill="none"
                  aria-hidden="true"
                >
                  <path
                    d="M9 4H16.5C17.88 4 19 5.12 19 6.5V17.5C19 18.88 17.88 20 16.5 20H9"
                    stroke="currentColor"
                    strokeWidth="1.6"
                    strokeLinecap="round"
                    strokeLinejoin="round"
                  />
                  <path
                    d="M4 12H14M14 12L10.8 8.8M14 12L10.8 15.2"
                    stroke="currentColor"
                    strokeWidth="1.6"
                    strokeLinecap="round"
                    strokeLinejoin="round"
                  />
                </svg>
              )}
              <span className="user-menu-item-label">
                {isAuthenticated ? '退出登录' : '登录'}
              </span>
            </button>
          </div>
        </div>
      )}
    </div>
  );
};
