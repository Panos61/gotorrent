import { DashboardLayout } from '@/components/layouts/dashboard-layout';
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from '@/components/ui/card';

const QUESTIONS = [
  {
    question: 'How do I add a torrent?',
    answer: 'Use Add torrent in the sidebar and choose a .torrent file.',
  },
  {
    question: 'Why is a torrent stuck on Connecting?',
    answer: 'The tracker has not answered yet, or it returned no peers.',
  },
  {
    question: 'What does Seeding mean?',
    answer: 'The download is complete and you are uploading to other peers.',
  },
  {
    question: 'Why is nothing happening?',
    answer: 'The dashboard is not connected to the daemon yet. It shows sample data.',
  },
];

export function HelpRoute() {
  return (
    <DashboardLayout title='Help'>
      <div className='w-full max-w-2xl space-y-4'>
        {QUESTIONS.map(({ question, answer }) => (
          <Card key={question} size='sm'>
            <CardHeader>
              <CardTitle>{question}</CardTitle>
            </CardHeader>
            <CardContent className='text-muted-foreground'>{answer}</CardContent>
          </Card>
        ))}
      </div>
    </DashboardLayout>
  );
}
