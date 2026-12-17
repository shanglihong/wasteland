import { createBrowserRouter, Navigate } from 'react-router-dom';
import { HomePage } from '@/pages/home';
import { SettingsPage } from '@/pages/settings';
import { RouteErrorFallback } from '../ui/AppErrorBoundary';
import { AppLayout } from './AppLayout';

export const router = createBrowserRouter([
  {
    element: <AppLayout />,
    errorElement: <RouteErrorFallback />,
    children: [
      {
        path: '/',
        element: <HomePage />,
      },
      {
        path: '/settings',
        element: <SettingsPage />,
      },
      {
        path: '*',
        element: <Navigate to="/" replace />,
      },
    ],
  },
]);
