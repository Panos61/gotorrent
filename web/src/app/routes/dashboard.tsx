import { DashboardLayout } from '@/components/layouts/dashboard-layout';
import { SpeedOverview } from '@/features/torrents/components/speed-overview';
import { TorrentsTable } from '@/features/torrents/components/torrents-table';

export function DashboardRoute() {
  return (
    <DashboardLayout title='Torrents'>
      <SpeedOverview />
      <TorrentsTable />
    </DashboardLayout>
  );
}
