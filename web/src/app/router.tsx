import { useState } from 'react';
import { createBrowserRouter } from 'react-router';
import { RouterProvider } from 'react-router/dom';

import { DashboardRoute } from '@/app/routes/dashboard';
import { HelpRoute } from '@/app/routes/help';
import { NotFoundRoute } from '@/app/routes/not-found';
import { SettingsRoute } from '@/app/routes/settings';

function createAppRouter() {
  return createBrowserRouter([
    { path: '/', element: <DashboardRoute /> },
    { path: '/settings', element: <SettingsRoute /> },
    { path: '/help', element: <HelpRoute /> },
    { path: '*', element: <NotFoundRoute /> },
  ]);
}

export function AppRouter() {
  const [router] = useState(createAppRouter);
  return <RouterProvider router={router} />;
}
