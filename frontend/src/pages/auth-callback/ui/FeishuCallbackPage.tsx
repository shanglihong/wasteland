import React, { useCallback } from 'react';
import { useLocation, useNavigate } from 'react-router-dom';
import { QrProviderIcon } from '@/entities/qr';
import { useLarkCallback } from '@/features/auth';
import './FeishuCallbackPage.css';

export const FeishuCallbackPage: React.FC = () => {
  const location = useLocation();
  const navigate = useNavigate();

  const handleBackHome = useCallback(() => {
    navigate('/', { replace: true });
  }, [navigate]);

  const viewState = useLarkCallback(location.search, handleBackHome);

  return (
    <main className="auth-callback-page">
      <div className="auth-callback-glow" aria-hidden="true" />

      <section
        className="auth-callback-card"
        role={viewState.status === 'error' ? 'alert' : 'status'}
        aria-live="polite"
      >
        <div className="auth-callback-brand">
          <QrProviderIcon provider="feishu" size={28} />
        </div>

        {viewState.status === 'processing' ? (
          <>
            <span className="auth-callback-spinner" aria-hidden="true" />
            <h1 className="auth-callback-title">正在完成飞书登录...</h1>
            <p className="auth-callback-desc">
              正在安全校验授权凭证并建立会话，请稍候
            </p>
          </>
        ) : (
          <>
            <h1 className="auth-callback-title">{viewState.title}</h1>
            <p className="auth-callback-desc">{viewState.message}</p>
            <button
              type="button"
              className="auth-callback-action"
              onClick={handleBackHome}
            >
              返回首页
            </button>
          </>
        )}
      </section>
    </main>
  );
};
