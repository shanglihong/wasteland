import { createBrowserRouter, Navigate } from 'react-router-dom';
import { FEISHU_CALLBACK_PATH } from '@/entities/qr';
import { FeishuCallbackPage } from '@/pages/auth-callback';
import { HomePage } from '@/pages/home';

export const router = createBrowserRouter([
  {
    path: '/',
    element: <HomePage />,
  },
  {
    path: FEISHU_CALLBACK_PATH,
    element: <FeishuCallbackPage />,
  },
  {
    path: '*',
    element: <Navigate to="/" replace />,
  },
]);
