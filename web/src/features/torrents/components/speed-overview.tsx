import { ArrowDownIcon, ArrowUpIcon } from 'lucide-react';
import { Area, AreaChart, CartesianGrid, XAxis, YAxis } from 'recharts';

import {
  Card,
  CardAction,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card';
import {
  type ChartConfig,
  ChartContainer,
  ChartTooltip,
  ChartTooltipContent,
} from '@/components/ui/chart';

import { formatRate } from '../format';
import { mockSpeedHistory } from '../mock-data';

const chartConfig = {
  download: { label: 'Download', color: 'var(--chart-1)' },
  upload: { label: 'Upload', color: 'var(--chart-2)' },
} satisfies ChartConfig;

function formatAge(secondsAgo: number) {
  return secondsAgo === 0 ? 'now' : `-${secondsAgo}s`;
}

const SERIES = [
  { key: 'download', icon: ArrowDownIcon },
  { key: 'upload', icon: ArrowUpIcon },
] as const;

export function SpeedOverview() {
  const latest = mockSpeedHistory[mockSpeedHistory.length - 1];

  return (
    <div className='grid gap-3 lg:grid-cols-[13rem_minmax(0,1fr)]'>
      <div className='grid grid-cols-2 gap-3 lg:grid-cols-1'>
        {SERIES.map(({ key, icon: Icon }) => {
          const { label, color } = chartConfig[key];
          const peak = Math.max(...mockSpeedHistory.map((point) => point[key]));

          return (
            <Card
              key={key}
              size='sm'
              className='justify-center'
              style={{
                backgroundImage: `linear-gradient(135deg, color-mix(in oklab, ${color} 18%, transparent), transparent 70%)`,
              }}
            >
              <CardContent className='flex items-center gap-3'>
                <div
                  className='flex size-9 shrink-0 items-center justify-center rounded-lg'
                  style={{
                    color,
                    backgroundColor: `color-mix(in oklab, ${color} 18%, transparent)`,
                  }}
                >
                  <Icon className='size-4' />
                </div>
                <div className='min-w-0'>
                  <p className='text-xs text-muted-foreground'>{label}</p>
                  <p className='text-xl leading-tight font-semibold tabular-nums'>
                    {formatRate(latest[key])}
                  </p>
                  <p className='text-xs text-muted-foreground tabular-nums'>
                    Peak {formatRate(peak)}
                  </p>
                </div>
              </CardContent>
            </Card>
          );
        })}
      </div>

      <Card size='sm'>
        <CardHeader>
          <CardTitle>Transfer speed</CardTitle>
          <CardDescription>Last minute</CardDescription>
          <CardAction className='flex gap-4 text-xs text-muted-foreground'>
            {SERIES.map(({ key }) => (
              <span key={key} className='flex items-center gap-1.5'>
                <span
                  className='h-0.5 w-3 rounded-full'
                  style={{ background: chartConfig[key].color }}
                />
                {chartConfig[key].label}
              </span>
            ))}
          </CardAction>
        </CardHeader>
        <CardContent>
          <ChartContainer config={chartConfig} className='aspect-auto h-28 w-full'>
            <AreaChart
              accessibilityLayer
              data={mockSpeedHistory}
              margin={{ top: 8, right: 12, bottom: 0, left: 0 }}
            >
              <defs>
                {SERIES.map(({ key }) => (
                  <linearGradient
                    key={key}
                    id={`fill-${key}`}
                    x1='0'
                    y1='0'
                    x2='0'
                    y2='1'
                  >
                    <stop
                      offset='0%'
                      stopColor={`var(--color-${key})`}
                      stopOpacity={0.35}
                    />
                    <stop
                      offset='100%'
                      stopColor={`var(--color-${key})`}
                      stopOpacity={0}
                    />
                  </linearGradient>
                ))}
              </defs>
              <CartesianGrid vertical={false} />
              <XAxis
                dataKey='secondsAgo'
                tickLine={false}
                axisLine={false}
                tickMargin={8}
                minTickGap={32}
                tickFormatter={formatAge}
              />
              <YAxis
                width={56}
                tickLine={false}
                axisLine={false}
                ticks={[0, 2_000_000, 4_000_000, 6_000_000]}
                domain={[0, 6_000_000]}
                tickFormatter={(value: number) => `${value / 1_000_000} MB/s`}
              />
              <ChartTooltip
                content={
                  <ChartTooltipContent
                    indicator='line'
                    labelFormatter={(_, payload) =>
                      formatAge(payload[0]?.payload.secondsAgo)
                    }
                    formatter={(value, name) => {
                      const series =
                        chartConfig[name as keyof typeof chartConfig];
                      return (
                        <div className='flex w-full items-center gap-2'>
                          <span
                            className='h-0.5 w-3 rounded-full'
                            style={{ background: series.color }}
                          />
                          <span className='text-muted-foreground'>
                            {series.label}
                          </span>
                          <span className='ml-auto pl-3 font-medium tabular-nums'>
                            {formatRate(Number(value))}
                          </span>
                        </div>
                      );
                    }}
                  />
                }
              />
              {SERIES.map(({ key }) => (
                <Area
                  key={key}
                  dataKey={key}
                  type='monotone'
                  stroke={`var(--color-${key})`}
                  strokeWidth={2}
                  fill={`url(#fill-${key})`}
                />
              ))}
            </AreaChart>
          </ChartContainer>
        </CardContent>
      </Card>
    </div>
  );
}
