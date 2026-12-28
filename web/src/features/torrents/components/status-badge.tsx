import {
  ArrowDownIcon,
  ArrowUpIcon,
  LoaderIcon,
  PauseIcon,
  TriangleAlertIcon,
} from 'lucide-react';

import { Badge } from '@/components/ui/badge';
import { cn } from '@/lib/utils';

import type { TorrentStatus } from '../types';

const STATUS = {
  connecting: { label: 'Connecting', icon: LoaderIcon, color: 'text-warning' },
  downloading: { label: 'Downloading', icon: ArrowDownIcon, color: 'text-live' },
  seeding: { label: 'Seeding', icon: ArrowUpIcon, color: 'text-success' },
  paused: { label: 'Paused', icon: PauseIcon, color: 'text-warning' },
  failed: { label: 'Error', icon: TriangleAlertIcon, color: 'text-destructive' },
};

export function StatusBadge({ status }: { status: TorrentStatus }) {
  const { label, icon: Icon, color } = STATUS[status];

  return (
    <Badge variant='outline' className={cn('px-1.5', color)}>
      <Icon
        className={cn(status === 'connecting' && 'motion-safe:animate-spin')}
      />
      {label}
    </Badge>
  );
}
