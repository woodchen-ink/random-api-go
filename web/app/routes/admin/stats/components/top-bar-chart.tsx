import { Bar, BarChart, XAxis, YAxis } from "recharts"

import { Card, CardContent, CardHeader, CardTitle } from "~/components/ui/card"
import {
  type ChartConfig,
  ChartContainer,
  ChartTooltip,
  ChartTooltipContent,
} from "~/components/ui/chart"
import { Skeleton } from "~/components/ui/skeleton"
import type { DomainCount } from "~/lib/types"
import { DOMAIN_LABEL } from "./rank-table"

const config = {
  count: { label: "调用", color: "var(--chart-1)" },
} satisfies ChartConfig

/** 近 30 天来源 Top 10 */
export function TopBarChart({ rows }: { rows: DomainCount[] | undefined }) {
  const data = (rows ?? [])
    .slice(0, 10)
    .map((r) => ({ name: DOMAIN_LABEL[r.domain] ?? r.domain, count: r.count }))
  return (
    <Card className="gap-2">
      <CardHeader>
        <CardTitle className="text-sm">近 30 天来源 Top 10</CardTitle>
      </CardHeader>
      <CardContent>
        {!rows ? (
          <Skeleton className="h-64" />
        ) : data.length === 0 ? (
          <p className="flex h-64 items-center justify-center text-sm text-foreground-muted">
            暂无数据
          </p>
        ) : (
          <ChartContainer config={config} className="h-64 w-full">
            <BarChart
              data={data}
              layout="vertical"
              margin={{ left: 8, right: 8 }}
            >
              <XAxis type="number" hide />
              <YAxis
                type="category"
                dataKey="name"
                tickLine={false}
                axisLine={false}
                width={120}
                tick={{ fontSize: 11 }}
              />
              <ChartTooltip content={<ChartTooltipContent />} />
              <Bar dataKey="count" fill="var(--color-count)" radius={4} />
            </BarChart>
          </ChartContainer>
        )}
      </CardContent>
    </Card>
  )
}
