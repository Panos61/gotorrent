import { EllipsisVerticalIcon } from 'lucide-react';
import { useState } from 'react';

import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';

import { formatBytes, formatEta, formatRate } from '../format';
import { mockTorrents } from '../mock-data';
import { StatusBadge } from './status-badge';

export function TorrentsTable() {
  const [selected, setSelected] = useState<ReadonlySet<number>>(new Set());

  const allSelected = selected.size === mockTorrents.length;

  function toggle(id: number, checked: boolean) {
    const next = new Set(selected);
    if (checked) next.add(id);
    else next.delete(id);
    setSelected(next);
  }

  function toggleAll(checked: boolean) {
    setSelected(new Set(checked ? mockTorrents.map((t) => t.id) : []));
  }

  return (
    <div className='space-y-3'>
      <div className='overflow-hidden rounded-lg border'>
        <Table>
          <TableHeader className='bg-muted'>
            <TableRow>
              <TableHead className='w-10 px-3'>
                <Checkbox
                  aria-label='Select all'
                  checked={allSelected}
                  indeterminate={selected.size > 0 && !allSelected}
                  onCheckedChange={toggleAll}
                />
              </TableHead>
              <TableHead>Name</TableHead>
              <TableHead>Status</TableHead>
              <TableHead>Progress</TableHead>
              <TableHead className='text-right'>Size</TableHead>
              <TableHead className='text-right'>Down</TableHead>
              <TableHead className='text-right'>Up</TableHead>
              <TableHead className='text-right'>Peers</TableHead>
              <TableHead className='text-right'>ETA</TableHead>
              <TableHead className='w-10' />
            </TableRow>
          </TableHeader>
          <TableBody>
            {mockTorrents.map((torrent) => {
              const percent = Math.floor(
                (torrent.downloadedBytes / torrent.sizeBytes) * 100,
              );

              return (
                <TableRow
                  key={torrent.id}
                  data-state={selected.has(torrent.id) ? 'selected' : undefined}
                >
                  <TableCell className='px-3'>
                    <Checkbox
                      aria-label={`Select ${torrent.name}`}
                      checked={selected.has(torrent.id)}
                      onCheckedChange={(checked) => toggle(torrent.id, checked)}
                    />
                  </TableCell>
                  <TableCell className='font-medium'>{torrent.name}</TableCell>
                  <TableCell>
                    <StatusBadge status={torrent.status} />
                  </TableCell>
                  <TableCell>
                    <div className='flex items-center gap-2'>
                      <div className='h-1.5 w-28 overflow-hidden rounded-full bg-muted'>
                        <div
                          className='h-full bg-primary'
                          style={{ width: `${percent}%` }}
                        />
                      </div>
                      <span className='tabular-nums'>{percent}%</span>
                    </div>
                  </TableCell>
                  <TableCell className='text-right tabular-nums'>
                    {formatBytes(torrent.sizeBytes)}
                  </TableCell>
                  <TableCell className='text-right tabular-nums'>
                    {formatRate(torrent.downloadRate)}
                  </TableCell>
                  <TableCell className='text-right tabular-nums'>
                    {formatRate(torrent.uploadRate)}
                  </TableCell>
                  <TableCell className='text-right tabular-nums'>
                    {torrent.peers}
                  </TableCell>
                  <TableCell className='text-right tabular-nums'>
                    {formatEta(torrent.etaSeconds)}
                  </TableCell>
                  <TableCell>
                    <DropdownMenu>
                      <DropdownMenuTrigger
                        render={<Button variant='ghost' size='icon-sm' />}
                      >
                        <EllipsisVerticalIcon />
                        <span className='sr-only'>
                          Actions for {torrent.name}
                        </span>
                      </DropdownMenuTrigger>
                      <DropdownMenuContent align='end' className='w-36'>
                        <DropdownMenuItem>
                          {torrent.status === 'paused' ||
                          torrent.status === 'failed'
                            ? 'Resume'
                            : 'Pause'}
                        </DropdownMenuItem>
                        <DropdownMenuSeparator />
                        <DropdownMenuItem variant='destructive'>
                          Remove
                        </DropdownMenuItem>
                      </DropdownMenuContent>
                    </DropdownMenu>
                  </TableCell>
                </TableRow>
              );
            })}
          </TableBody>
        </Table>
      </div>
      <p className='text-sm text-muted-foreground'>
        {selected.size} of {mockTorrents.length} torrents selected
      </p>
    </div>
  );
}
