import type { CSSProperties, ReactNode } from 'react';

import { AppSidebar } from '@/components/layouts/app-sidebar';
import { Separator } from '@/components/ui/separator';
import {
  SidebarInset,
  SidebarProvider,
  SidebarTrigger,
} from '@/components/ui/sidebar';

type DashboardLayoutProps = {
  title: string;
  children: ReactNode;
};

export function DashboardLayout({ title, children }: DashboardLayoutProps) {
  return (
    <SidebarProvider
      style={
        {
          '--sidebar-width': 'calc(var(--spacing) * 72)',
          '--header-height': 'calc(var(--spacing) * 12)',
        } as CSSProperties
      }
    >
      <AppSidebar variant='inset' />
      <SidebarInset>
        <header className='flex h-(--header-height) shrink-0 items-center gap-2 border-b px-4 lg:px-6'>
          <SidebarTrigger className='-ml-1' />
          <Separator
            orientation='vertical'
            className='mx-2 h-4 data-vertical:self-auto'
          />
          <h1 className='text-base font-medium'>{title}</h1>
        </header>
        <div className='flex flex-1 flex-col gap-4 p-4 lg:p-6'>{children}</div>
      </SidebarInset>
    </SidebarProvider>
  );
}
