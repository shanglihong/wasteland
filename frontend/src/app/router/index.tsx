import { createBrowserRouter, Navigate } from 'react-router-dom';
import { HomePage } from '@/pages/home';
import { SettingsPage } from '@/pages/settings';
import { AppLayout } from './AppLayout';

export const router = createBrowserRouter([
  {
    element: <AppLayout />,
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
