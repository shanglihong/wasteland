import React, { useId, useRef, useState } from 'react';
import type { AuthProvider } from '@/shared/config';
import {
  DEFAULT_QR_PROVIDER,
  FeishuQrCode,
  QR_CHANNELS,
  QrProviderIcon,
  getQrChannel,
} from '@/entities/qr';
import { requestFeishuAuthorize } from '../api/authApi';
import './QrLoginPanel.css';

export interface QrLoginPanelProps {
  id?: string;
  onClose?: () => void;
}

export const QrLoginPanel: React.FC<QrLoginPanelProps> = ({ id, onClose }) => {
  const [activeProvider, setActiveProvider] =
    useState<AuthProvider>(DEFAULT_QR_PROVIDER);
  const titleId = useId();
  const panelIdPrefix = useId();
  const tabRefs = useRef<Array<HTMLButtonElement | null>>([]);

  const handleTabKeyDown = (
    event: React.KeyboardEvent<HTMLButtonElement>,
    index: number,
  ) => {
    const total = QR_CHANNELS.length;
    let nextIndex: number | null = null;

    if (event.key === 'ArrowRight') {
      nextIndex = (index + 1) % total;
    } else if (event.key === 'ArrowLeft') {
      nextIndex = (index - 1 + total) % total;
    } else if (event.key === 'Home') {
      nextIndex = 0;
    } else if (event.key === 'End') {
      nextIndex = total - 1;
    }

    if (nextIndex === null) {
      return;
    }

    event.preventDefault();
    const nextChannel = QR_CHANNELS[nextIndex];
    if (nextChannel) {
      setActiveProvider(nextChannel.provider);
      tabRefs.current[nextIndex]?.focus();
    }
  };

  const currentChannel = getQrChannel(activeProvider);
  const defaultChannel = getQrChannel(DEFAULT_QR_PROVIDER);

  return (
    <div
      id={id}
      className="qr-login-panel"
      role="dialog"
      aria-labelledby={titleId}
    >
      <div className="qr-login-header">
        <h2 id={titleId} className="qr-login-title">
          扫码登录
        </h2>
        {onClose && (
          <button
            type="button"
            className="qr-login-close"
            onClick={onClose}
            aria-label="关闭扫码登录"
          >
            <svg
              width="14"
              height="14"
              viewBox="0 0 24 24"
              fill="none"
              aria-hidden="true"
            >
              <path
                d="M6.5 6.5L17.5 17.5M17.5 6.5L6.5 17.5"
                stroke="currentColor"
                strokeWidth="1.8"
                strokeLinecap="round"
              />
            </svg>
          </button>
        )}
      </div>

      <div className="qr-login-tabs" role="tablist" aria-label="扫码登录渠道">
        {QR_CHANNELS.map((channel, index) => {
          const selected = channel.provider === activeProvider;
          const tabId = `${panelIdPrefix}-tab-${channel.provider}`;
          const tabPanelId = `${panelIdPrefix}-panel-${channel.provider}`;
          return (
            <button
              key={channel.provider}
              ref={(node) => {
                tabRefs.current[index] = node;
              }}
              id={tabId}
              type="button"
              role="tab"
              aria-selected={selected}
              aria-controls={selected ? tabPanelId : undefined}
              tabIndex={selected ? 0 : -1}
              className={`qr-login-tab${selected ? ' is-active' : ''}${!channel.available ? ' is-upcoming' : ''}`}
              onClick={() => setActiveProvider(channel.provider)}
              onKeyDown={(event) => handleTabKeyDown(event, index)}
            >
              <QrProviderIcon
                provider={channel.provider}
                size={16}
                className="qr-login-tab-icon"
              />
              <span className="qr-login-tab-label">{channel.label}</span>
              {channel.badge && (
                <span className="qr-login-tab-badge">{channel.badge}</span>
              )}
            </button>
          );
        })}
      </div>

      <div
        id={`${panelIdPrefix}-panel-${currentChannel.provider}`}
        role="tabpanel"
        aria-labelledby={`${panelIdPrefix}-tab-${currentChannel.provider}`}
        className="qr-login-body"
      >
        {currentChannel.available && currentChannel.provider === 'feishu' ? (
          <FeishuQrCode requestAuthorize={requestFeishuAuthorize} />
        ) : (
          <div className="qr-login-upcoming">
            <div className="qr-login-upcoming-icon">
              <QrProviderIcon provider={currentChannel.provider} size={32} />
            </div>
            <p className="qr-login-upcoming-title">
              {currentChannel.label}扫码登录即将支持
            </p>
            <p className="qr-login-upcoming-desc">{currentChannel.hint}</p>
            <button
              type="button"
              className="qr-login-action-btn"
              onClick={() => setActiveProvider(DEFAULT_QR_PROVIDER)}
            >
              使用{defaultChannel.label}扫码登录
            </button>
          </div>
        )}
      </div>
    </div>
  );
};
