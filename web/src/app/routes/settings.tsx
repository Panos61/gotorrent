import { DashboardLayout } from '@/components/layouts/dashboard-layout';
import { SettingsForm } from '@/features/settings/components/settings-form';

export function SettingsRoute() {
  return (
    <DashboardLayout title='Settings'>
      <SettingsForm />
    </DashboardLayout>
  );
}
