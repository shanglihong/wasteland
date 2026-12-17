import React from 'react';
import { Outlet } from 'react-router-dom';
import { ToastViewport } from '@/shared/ui';
import { useAuthSessionBootstrap } from '@/features/auth';

interface AppLayoutOutletContext {
  isSessionReady?: boolean;
}

/**
 * 路由根布局：在任意页面（首页 / 设置页）统一探测当前登录会话与用户主档（含微信读书绑定态），
 * 并承载跨页面持久化的全局悬浮通知容器。
 */
export const AppLayout: React.FC = () => {
  const isSessionReady = useAuthSessionBootstrap();

  return (
    <>
      <Outlet context={{ isSessionReady } satisfies AppLayoutOutletContext} />
      <ToastViewport />
    </>
  );
};
