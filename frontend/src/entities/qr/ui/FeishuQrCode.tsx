import React from 'react';
import { getQrChannel } from '../config/channels';
import { useFeishuQrCode } from '../model/useFeishuQrCode';
import './FeishuQrCode.css';

export const FeishuQrCode: React.FC = () => {
  const { containerId, containerRef, qrEntity, reload } = useFeishuQrCode();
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

        {qrEntity.status === 'unconfigured' && (
          <div className="feishu-qr-overlay feishu-qr-overlay--notice">
            <span className="feishu-qr-overlay-title">尚未配置飞书应用参数</span>
            {import.meta.env.DEV ? (
              <p className="feishu-qr-overlay-desc">
                请在本地环境变量中配置 <code>VITE_FEISHU_CLIENT_ID</code>
                （或 <code>VITE_FEISHU_QR_GOTO</code>）后刷新即可展示官方飞书二维码。
              </p>
            ) : (
              <p className="feishu-qr-overlay-desc">
                当前环境尚未完成飞书扫码登录配置，请联系管理员处理。
              </p>
            )}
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
              ? '参考 frontend/.env.example 完成飞书扫码应用配置'
              : '飞书登录服务暂不可用'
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
