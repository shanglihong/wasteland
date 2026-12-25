import React, { useCallback, useEffect, useId, useRef, useState } from 'react';
import { useSelector } from 'react-redux';
import { getAuthProviderLabel } from '@/shared/config';
import { useDismissableLayer } from '@/shared/lib';
import { BookOpenIcon, FeedbackBubble, type FeedbackTone } from '@/shared/ui';
import {
  UserAvatar,
  selectCurrentUser,
  selectIsWeReadBound,
} from '@/entities/user';
import {
  QrLoginPanel,
  createAuthFeedbackNotice,
  useAuthActions,
  type AuthFeedbackNotice,
} from '@/features/auth';
import './UserMenuWidget.css';

export interface UserMenuWidgetProps {
  onOpenReading?: () => void;
  onOpenSettings?: () => void;
  externalFeedback?: AuthFeedbackNotice | null;
}

const INFO_FEEDBACK_DURATION_MS = 2200;
const ERROR_FEEDBACK_DURATION_MS = 5000;

export const UserMenuWidget: React.FC<UserMenuWidgetProps> = ({
  onOpenReading,
  onOpenSettings,
  externalFeedback,
}) => {
  const currentUser = useSelector(selectCurrentUser);
  const isWeReadBound = useSelector(selectIsWeReadBound);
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

  useDismissableLayer({
    isOpen: panelOpen,
    containerRef,
    onDismiss: (restoreFocus) => {
      setPanelOpen(false);
      if (restoreFocus) {
        triggerRef.current?.focus();
      }
    },
  });

  // 仅在已登录用户菜单展开时监听菜单项键盘方向导航
  useEffect(() => {
    if (!panelOpen || !isAuthenticated) {
      return;
    }

    const handleKeyDown = (event: KeyboardEvent) => {
      if (
        event.key !== 'ArrowDown' &&
        event.key !== 'ArrowUp' &&
        event.key !== 'Home' &&
        event.key !== 'End'
      ) {
        return;
      }

      if (!containerRef.current?.contains(document.activeElement)) {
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

    document.addEventListener('keydown', handleKeyDown);
    return () => {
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

  const handleOpenReading = () => {
    setPanelOpen(false);
    if (onOpenReading) {
      onOpenReading();
      return;
    }
    triggerRef.current?.focus();
  };

  const handleOpenSettings = () => {
    setPanelOpen(false);
    if (onOpenSettings) {
      onOpenSettings();
      return;
    }
    triggerRef.current?.focus();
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
      </button>

      {feedback && (
        <FeedbackBubble
          message={feedback.message}
          tone={feedback.tone}
          className="user-menu-feedback"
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
          <div className="user-menu-header" role="presentation">
            <UserAvatar user={currentUser} size="sm" />
            <div className="user-menu-identity">
              <span className="user-menu-name" title={currentUser.name}>
                {currentUser.name}
              </span>
              <div className="user-menu-badges">
                <span className="user-menu-badge">
                  {getAuthProviderLabel(currentUser.provider)}
                </span>
                <span
                  className={`user-menu-weread-badge${isWeReadBound ? ' is-bound' : ''}`}
                  title={
                    isWeReadBound ? '已绑定微信读书' : '未绑定微信读书'
                  }
                >
                  {isWeReadBound && (
                    <span className="user-menu-weread-dot" aria-hidden="true" />
                  )}
                  {isWeReadBound ? '微信读书' : '微信读书 未绑定'}
                </span>
              </div>
            </div>
          </div>

          <div className="user-menu-group" role="group">
            {onOpenReading && (
              <button
                type="button"
                role="menuitem"
                className="user-menu-item"
                onClick={handleOpenReading}
              >
                <BookOpenIcon className="user-menu-item-icon" />
                <span className="user-menu-item-label">阅读工作台</span>
              </button>
            )}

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
                <circle
                  cx="12"
                  cy="12"
                  r="3"
                  stroke="currentColor"
                  strokeWidth="1.6"
                />
                <path
                  d="M19.4 15A1.65 1.65 0 0019.73 16.82L19.79 16.88A2 2 0 1116.96 19.71L16.9 19.65A1.65 1.65 0 0015.08 19.32A1.65 1.65 0 0014.08 20.83V21A2 2 0 1110.08 21V20.91A1.65 1.65 0 009 19.4A1.65 1.65 0 007.18 19.73L7.12 19.79A2 2 0 114.29 16.96L4.35 16.9A1.65 1.65 0 004.68 15.08A1.65 1.65 0 003.17 14.08H3A2 2 0 113 10.08H3.09A1.65 1.65 0 004.6 9A1.65 1.65 0 004.27 7.18L4.21 7.12A2 2 0 117.04 4.29L7.1 4.35A1.65 1.65 0 008.92 4.68H9A1.65 1.65 0 0010 3.17V3A2 2 0 1114 3V3.09A1.65 1.65 0 0015 4.6A1.65 1.65 0 0016.82 4.27L16.88 4.21A2 2 0 1119.71 7.04L19.65 7.1A1.65 1.65 0 0019.32 8.92V9A1.65 1.65 0 0020.83 10H21A2 2 0 1121 14H20.91A1.65 1.65 0 0019.4 15Z"
                  stroke="currentColor"
                  strokeWidth="1.5"
                  strokeLinecap="round"
                  strokeLinejoin="round"
                />
              </svg>
              <span className="user-menu-item-label">设置</span>
            </button>
          </div>

          <div className="user-menu-divider" role="separator" />

          <div className="user-menu-group" role="group">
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
