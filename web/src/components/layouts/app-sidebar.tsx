import {
  ArrowDownIcon,
  ArrowUpIcon,
  CircleHelpIcon,
  CirclePlusIcon,
  CommandIcon,
  ListIcon,
  PauseIcon,
  SearchIcon,
  Settings2Icon,
} from 'lucide-react';
import type { ComponentProps } from 'react';
import { Link, useLocation } from 'react-router';

import {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarGroup,
  SidebarGroupContent,
  SidebarHeader,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
} from '@/components/ui/sidebar';

const MAIN_ITEMS = [
  { title: 'All torrents', icon: ListIcon },
  { title: 'Downloading', icon: ArrowDownIcon },
  { title: 'Seeding', icon: ArrowUpIcon },
  { title: 'Paused', icon: PauseIcon },
];

const SECONDARY_ITEMS = [
  { title: 'Settings', icon: Settings2Icon, to: '/settings' },
  { title: 'Get Help', icon: CircleHelpIcon, to: '/help' },
  { title: 'Search', icon: SearchIcon },
];

export function AppSidebar(props: ComponentProps<typeof Sidebar>) {
  const { pathname } = useLocation()

  return (
    <Sidebar collapsible='offcanvas' {...props}>
      <SidebarHeader>
        <SidebarMenu>
          <SidebarMenuItem>
            <SidebarMenuButton
              className='data-[slot=sidebar-menu-button]:p-1.5!'
              render={<Link to='/' />}
            >
              <CommandIcon className='size-5!' />
              <span className='text-base font-semibold'>gotorrent</span>
            </SidebarMenuButton>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarHeader>

      <SidebarContent>
        <SidebarGroup>
          <SidebarGroupContent className='flex flex-col gap-2'>
            <SidebarMenu>
              <SidebarMenuItem>
                <SidebarMenuButton className='bg-primary text-primary-foreground hover:bg-primary/90 hover:text-primary-foreground active:bg-primary/90 active:text-primary-foreground'>
                  <CirclePlusIcon />
                  <span>Add torrent</span>
                </SidebarMenuButton>
              </SidebarMenuItem>
            </SidebarMenu>
            <SidebarMenu>
              {MAIN_ITEMS.map(({ title, icon: Icon }, index) => (
                <SidebarMenuItem key={title}>
                  <SidebarMenuButton
                    isActive={index === 0 && pathname === '/'}
                    render={index === 0 ? <Link to="/" /> : undefined}
                  >
                    <Icon />
                    <span>{title}</span>
                  </SidebarMenuButton>
                </SidebarMenuItem>
              ))}
            </SidebarMenu>
          </SidebarGroupContent>
        </SidebarGroup>

        <SidebarGroup className='mt-auto'>
          <SidebarGroupContent>
            <SidebarMenu>
              {SECONDARY_ITEMS.map(({ title, icon: Icon, to }) => (
                <SidebarMenuItem key={title}>
                  <SidebarMenuButton
                    isActive={pathname === to}
                    render={to ? <Link to={to} /> : undefined}
                  >
                    <Icon />
                    <span>{title}</span>
                  </SidebarMenuButton>
                </SidebarMenuItem>
              ))}
            </SidebarMenu>
          </SidebarGroupContent>
        </SidebarGroup>
      </SidebarContent>

      <SidebarFooter>
        <p className='flex items-center gap-2 p-2 text-sm text-muted-foreground'>
          <span className='size-2 rounded-full bg-warning' />
          Daemon not connected
        </p>
      </SidebarFooter>
    </Sidebar>
  );
}
