import { useState } from "react"
import { useQuery } from "@tanstack/react-query"
import { Area, AreaChart, CartesianGrid, XAxis, YAxis } from "recharts"

import { Card, CardContent, CardHeader, CardTitle } from "~/components/ui/card"
import {
  type ChartConfig,
  ChartContainer,
  ChartTooltip,
  ChartTooltipContent,
} from "~/components/ui/chart"
import { Skeleton } from "~/components/ui/skeleton"
import { Tabs, TabsList, TabsTrigger } from "~/components/ui/tabs"
import { api } from "~/lib/api"
import { queryKeys } from "~/lib/query"
import type { DailyPoint } from "~/lib/types"

const config = {
  count: { label: "调用", color: "var(--chart-1)" },
} satisfies ChartConfig

export function TrendChart() {
  const [days, setDays] = useState(30)
  const { data, isPending, isError } = useQuery({
    queryKey: queryKeys.domainTrend(days),
    queryFn: () =>
      api.get<{ days: number; series: DailyPoint[] }>(
        `/api/admin/domain-stats/trend?days=${days}`
      ),
  })

  return (
    <Card className="gap-2">
      <CardHeader className="flex flex-row items-center justify-between">
        <CardTitle className="text-sm">每日调用</CardTitle>
        <Tabs value={String(days)} onValueChange={(v) => setDays(Number(v))}>
          <TabsList>
            <TabsTrigger value="7">7 天</TabsTrigger>
            <TabsTrigger value="30">30 天</TabsTrigger>
            <TabsTrigger value="90">90 天</TabsTrigger>
          </TabsList>
        </Tabs>
      </CardHeader>
      <CardContent>
        {isPending ? (
          <Skeleton className="h-64" />
        ) : isError ? (
          <p className="flex h-64 items-center justify-center text-sm text-foreground-muted">
            趋势加载失败
          </p>
        ) : (
          <ChartContainer config={config} className="h-64 w-full">
            <AreaChart
              data={data.series}
              margin={{ left: 4, right: 8, top: 8 }}
            >
              <CartesianGrid vertical={false} />
              <XAxis
                dataKey="date"
                tickLine={false}
                axisLine={false}
                tickFormatter={(v: string) => v.slice(5)}
                minTickGap={24}
              />
              <YAxis
                tickLine={false}
                axisLine={false}
                width={48}
                allowDecimals={false}
              />
              <ChartTooltip content={<ChartTooltipContent />} />
              <Area
                dataKey="count"
                type="monotone"
                stroke="var(--color-count)"
                fill="var(--color-count)"
                fillOpacity={0.15}
                strokeWidth={2}
              />
            </AreaChart>
          </ChartContainer>
        )}
      </CardContent>
    </Card>
  )
}
