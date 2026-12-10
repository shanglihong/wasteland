import React, { useCallback } from 'react';
import { useLocation, useNavigate } from 'react-router-dom';
import { QrProviderIcon } from '@/entities/qr';
import { createAuthErrorRouteState, useLarkCallback } from '@/features/auth';
import './FeishuCallbackPage.css';

export const FeishuCallbackPage: React.FC = () => {
  const location = useLocation();
  const navigate = useNavigate();

  const handleSuccess = useCallback(() => {
    navigate('/', { replace: true });
  }, [navigate]);

  const handleError = useCallback(
    (message: string) => {
      navigate('/', {
        replace: true,
        state: createAuthErrorRouteState(message),
      });
    },
    [navigate],
  );

  useLarkCallback({
    search: location.search,
    onSuccess: handleSuccess,
    onError: handleError,
  });

  return (
    <main className="auth-callback-page">
      <div className="auth-callback-glow" aria-hidden="true" />

      <section className="auth-callback-card" role="status" aria-live="polite">
        <div className="auth-callback-brand">
          <QrProviderIcon provider="feishu" size={28} />
        </div>
        <span className="auth-callback-spinner" aria-hidden="true" />
        <h1 className="auth-callback-title">正在完成飞书登录...</h1>
        <p className="auth-callback-desc">
          正在安全校验授权凭证并建立会话，请稍候
        </p>
      </section>
    </main>
  );
};
