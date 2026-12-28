import { Button } from '@/components/ui/button';
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card';
import { Checkbox } from '@/components/ui/checkbox';
import { Input } from '@/components/ui/input';

const SECTIONS = [
  {
    title: 'Downloads',
    description: 'Where files are saved.',
    fields: [{ label: 'Download folder', type: 'text', value: '~/Downloads' }],
    toggles: [{ label: 'Start torrents when added', checked: true }],
  },
  {
    title: 'Connection',
    description: 'How peers reach you.',
    fields: [
      { label: 'Listening port', type: 'number', value: '6881' },
      { label: 'Max peers per torrent', type: 'number', value: '50' },
    ],
    toggles: [],
  },
  {
    title: 'Speed limits',
    description: 'In KB/s. 0 means unlimited.',
    fields: [
      { label: 'Download limit', type: 'number', value: '0' },
      { label: 'Upload limit', type: 'number', value: '0' },
    ],
    toggles: [{ label: 'Keep seeding after download', checked: true }],
  },
];

export function SettingsForm() {
  return (
    <form
      className='w-full max-w-2xl space-y-4'
      onSubmit={(event) => event.preventDefault()}
    >
      {SECTIONS.map((section) => (
        <Card key={section.title}>
          <CardHeader>
            <CardTitle>{section.title}</CardTitle>
            <CardDescription>{section.description}</CardDescription>
          </CardHeader>
          <CardContent className='space-y-3'>
            {section.fields.map((field) => (
              <label key={field.label} className='block space-y-1.5 text-sm'>
                <span>{field.label}</span>
                <Input type={field.type} defaultValue={field.value} />
              </label>
            ))}
            {section.toggles.map((toggle) => (
              <label key={toggle.label} className='flex items-center gap-2 text-sm'>
                <Checkbox defaultChecked={toggle.checked} />
                {toggle.label}
              </label>
            ))}
          </CardContent>
        </Card>
      ))}
      <div className='flex items-center gap-3'>
        <Button type='submit' disabled>
          Save changes
        </Button>
        <p className='text-sm text-muted-foreground'>
          Settings can't be saved yet.
        </p>
      </div>
    </form>
  );
}
