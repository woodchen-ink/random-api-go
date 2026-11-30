import { useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { RefreshCw } from "lucide-react"
import { useSearchParams } from "react-router"
import { toast } from "sonner"

import type { Route } from "./+types/route"
import { PageHeader } from "~/components/page-header"
import { Button } from "~/components/ui/button"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "~/components/ui/tabs"
import { api, errorText } from "~/lib/api"
import { formatNumber } from "~/lib/format"
import { queryKeys } from "~/lib/query"
import { adminMeta } from "~/lib/seo"
import type { DomainCount, DomainStats, StatsRange } from "~/lib/types"
import { BlockedPanel } from "./components/blocked-panel"
import { PathDrilldown } from "./components/path-drilldown"
import { RankTable } from "./components/rank-table"
import { TopBarChart } from "./components/top-bar-chart"
import { TrendChart } from "./components/trend-chart"

export const meta: Route.MetaFunction = () => adminMeta("来源统计")

const TABS = [
  { value: "overview", label: "总览" },
  { value: "24h", label: "24 小时" },
  { value: "7d", label: "7 天" },
  { value: "30d", label: "30 天" },
  { value: "total", label: "历史" },
  { value: "blocked", label: "黑名单" },
] as const

export default function StatsPage() {
  const queryClient = useQueryClient()
  const [params, setParams] = useSearchParams()
  const tab = TABS.some((t) => t.value === params.get("tab"))
    ? params.get("tab")!
    : "overview"
  const [drill, setDrill] = useState<{
    domain: string
    range: StatsRange
  } | null>(null)

  // 不自动轮询: 下钻或切换禁用时表格不跳动, 由右上角按钮手动刷新
  const { data, isPending, isFetching, refetch, dataUpdatedAt } = useQuery({
    queryKey: queryKeys.domainStats,
    queryFn: () => api.get<DomainStats>("/api/admin/domain-stats"),
  })

  const block = useMutation({
    mutationFn: ({ domain, blocked }: { domain: string; blocked: boolean }) =>
      api.put("/api/admin/domain-stats/block", { domain, blocked }),
    onSuccess: (_, { domain, blocked }) => {
      // 局部更新开关状态, 不重新拉整张排行
      queryClient.setQueryData<DomainStats>(queryKeys.domainStats, (prev) => {
        if (!prev) return prev
        const patch = (list: DomainCount[]) =>
          list.map((r) =>
            r.domain === domain ? { ...r, isBlocked: blocked } : r
          )
        return {
          ...prev,
          top24Hours: patch(prev.top24Hours),
          top7Days: patch(prev.top7Days),
          top30Days: patch(prev.top30Days),
          topTotal: patch(prev.topTotal),
        }
      })
      queryClient.invalidateQueries({ queryKey: queryKeys.blocked })
      toast.success(blocked ? `已禁用 ${domain}` : `已解除 ${domain}`)
    },
    onError: (e) => toast.error(errorText(e)),
  })

  const rankProps = (range: StatsRange, rows: DomainCount[] | undefined) => ({
    rows,
    loading: isPending,
    onPick: (domain: string) => setDrill({ domain, range }),
    onToggleBlock: (domain: string, blocked: boolean) =>
      block.mutate({ domain, blocked }),
  })

  return (
    <div className="flex h-full min-h-0 flex-col">
      <PageHeader
        title="来源统计"
        description={
          dataUpdatedAt
            ? `按 Referer 域名统计随机接口调用 · 更新于 ${new Date(dataUpdatedAt).toLocaleTimeString("zh-CN", { hour12: false })}`
            : "按 Referer 域名统计随机接口调用"
        }
        actions={
          <Button
            variant="outline"
            onClick={() => refetch()}
            disabled={isFetching}
          >
            <RefreshCw className={isFetching ? "animate-spin" : undefined} />
            刷新
          </Button>
        }
      />

      <dl className="mb-4 grid grid-cols-2 gap-px overflow-hidden rounded-xl border bg-border lg:grid-cols-4">
        {(
          [
            ["今日", data?.summary.today],
            ["近 7 天", data?.summary.week],
            ["近 30 天", data?.summary.month],
            ["历史累计", data?.summary.total],
          ] as const
        ).map(([k, v]) => (
          <div key={k} className="bg-card px-4 py-3">
            <dt className="text-xs text-foreground-subtle">{k}调用</dt>
            <dd className="mt-1 font-mono text-xl tabular-nums">
              {v === undefined ? "—" : formatNumber(v)}
            </dd>
          </div>
        ))}
      </dl>

      <Tabs
        value={tab}
        onValueChange={(v) =>
          setParams(
            (p) => (v === "overview" ? p.delete("tab") : p.set("tab", v), p),
            { replace: true }
          )
        }
        className="flex min-h-0 flex-1 flex-col"
      >
        {/* 横向滚动放在外层容器: 直接加在定高的 TabsList 上会同时触发纵向滚动条 */}
        <div className="-mx-1 shrink-0 [scrollbar-width:none] overflow-x-auto px-1">
          <TabsList className="w-max">
            {TABS.map((t) => (
              <TabsTrigger key={t.value} value={t.value}>
                {t.label}
              </TabsTrigger>
            ))}
          </TabsList>
        </div>
        <TabsContent
          value="overview"
          className="grid gap-4 pt-2 xl:grid-cols-[3fr_2fr]"
        >
          <TrendChart />
          <TopBarChart rows={data?.top30Days} />
        </TabsContent>
        <TabsContent value="24h" className="min-h-0 flex-1 pt-2">
          <RankTable {...rankProps("24h", data?.top24Hours)} />
        </TabsContent>
        <TabsContent value="7d" className="min-h-0 flex-1 pt-2">
          <RankTable {...rankProps("7d", data?.top7Days)} />
        </TabsContent>
        <TabsContent value="30d" className="min-h-0 flex-1 pt-2">
          <RankTable {...rankProps("30d", data?.top30Days)} />
        </TabsContent>
        <TabsContent value="total" className="min-h-0 flex-1 pt-2">
          <RankTable {...rankProps("total", data?.topTotal)} />
        </TabsContent>
        <TabsContent value="blocked" className="min-h-0 flex-1 pt-2">
          <BlockedPanel
            onChanged={() =>
              queryClient.invalidateQueries({ queryKey: queryKeys.domainStats })
            }
          />
        </TabsContent>
      </Tabs>

      <PathDrilldown
        drill={drill}
        onClose={() => setDrill(null)}
        onRangeChange={(range) => drill && setDrill({ ...drill, range })}
      />
    </div>
  )
}
