import React from 'react';
import { Outlet } from 'react-router-dom';
import { useAuthSessionBootstrap } from '@/features/auth';
import { useWeReadBindingBootstrap } from '@/features/weread-binding';

interface AppLayoutOutletContext {
  isSessionReady: boolean;
}

/**
 * 路由根布局：在任意页面（首页 / 设置页）统一恢复登录会话与微信读书绑定状态。
 */
export const AppLayout: React.FC = () => {
  const isSessionReady = useAuthSessionBootstrap();
  useWeReadBindingBootstrap();

  return <Outlet context={{ isSessionReady } satisfies AppLayoutOutletContext} />;
};
