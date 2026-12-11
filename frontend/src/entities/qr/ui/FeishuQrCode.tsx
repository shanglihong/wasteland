import React from 'react';
import { getQrChannel } from '../config/channels';
import type { FeishuAuthorizeLoader } from '../model/types';
import { useFeishuQrCode } from '../model/useFeishuQrCode';
import './FeishuQrCode.css';

export interface FeishuQrCodeProps {
  requestAuthorize: FeishuAuthorizeLoader;
}

export const FeishuQrCode: React.FC<FeishuQrCodeProps> = ({
  requestAuthorize,
}) => {
  const { containerId, containerRef, qrEntity, reload } =
    useFeishuQrCode(requestAuthorize);
  const feishuChannel = getQrChannel('feishu');

  return (
    <div className="feishu-qr">
      <div
        className={`feishu-qr-stage${qrEntity.status === 'ready' ? ' is-ready' : ''}`}
      >
        <div
          id={containerId}
          ref={containerRef}
          className="feishu-qr-sdk-mount"
          aria-hidden={qrEntity.status !== 'ready'}
        />

        {qrEntity.status === 'loading' && (
          <div className="feishu-qr-overlay" role="status" aria-live="polite">
            <span className="feishu-qr-spinner" aria-hidden="true" />
            <span className="feishu-qr-overlay-title">正在加载飞书二维码...</span>
          </div>
        )}

        {qrEntity.status === 'scanned' && (
          <div className="feishu-qr-overlay" role="status" aria-live="polite">
            <span className="feishu-qr-spinner" aria-hidden="true" />
            <span className="feishu-qr-overlay-title">扫码成功，正在跳转授权...</span>
          </div>
        )}

        {qrEntity.status === 'unconfigured' && (
          <div className="feishu-qr-overlay feishu-qr-overlay--notice">
            <span className="feishu-qr-overlay-title">尚未配置飞书应用参数</span>
          </div>
        )}

        {qrEntity.status === 'error' && (
          <div className="feishu-qr-overlay" role="alert">
            <span className="feishu-qr-overlay-title">二维码加载失败</span>
            <p className="feishu-qr-overlay-desc">{qrEntity.errorMessage}</p>
            <button
              type="button"
              className="feishu-qr-retry-btn"
              onClick={reload}
            >
              重新加载
            </button>
          </div>
        )}
      </div>

      <div className="feishu-qr-footer">
        <p className="feishu-qr-hint">
          {qrEntity.status === 'unconfigured'
            ? import.meta.env.DEV
              ? '请联系管理员完成对应环境的飞书扫码应用配置'
              : '飞书登录服务暂不可用'
            : qrEntity.status === 'scanned'
              ? '请在飞书完成授权确认'
              : feishuChannel.hint}
        </p>
        {qrEntity.status === 'ready' && (
          <button
            type="button"
            className="feishu-qr-refresh-btn"
            onClick={reload}
          >
            刷新二维码
          </button>
        )}
      </div>
    </div>
  );
};
