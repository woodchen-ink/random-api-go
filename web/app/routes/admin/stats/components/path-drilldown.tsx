import { useQuery } from "@tanstack/react-query"

import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "~/components/ui/dialog"
import { Skeleton } from "~/components/ui/skeleton"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "~/components/ui/table"
import { Tabs, TabsList, TabsTrigger } from "~/components/ui/tabs"
import { api, errorText } from "~/lib/api"
import { formatNumber } from "~/lib/format"
import { queryKeys } from "~/lib/query"
import type { PathCount, StatsRange } from "~/lib/types"
import { DOMAIN_LABEL } from "./rank-table"

const RANGES: [StatsRange, string][] = [
  ["24h", "24 小时"],
  ["7d", "7 天"],
  ["30d", "30 天"],
  ["total", "历史"],
]

/** 某个来源域名调用了哪些接口 */
export function PathDrilldown({
  drill,
  onClose,
  onRangeChange,
}: {
  drill: { domain: string; range: StatsRange } | null
  onClose: () => void
  onRangeChange: (r: StatsRange) => void
}) {
  const { data, isPending, isError, error } = useQuery({
    queryKey: queryKeys.domainPaths(drill?.domain ?? "", drill?.range ?? "24h"),
    queryFn: () =>
      api.get<{ paths: PathCount[] }>(
        `/api/admin/domain-stats/paths?domain=${encodeURIComponent(drill!.domain)}&range=${drill!.range}`
      ),
    enabled: drill !== null,
  })
  const total = data?.paths.reduce((s, p) => s + p.count, 0) ?? 0

  return (
    <Dialog open={drill !== null} onOpenChange={(o) => !o && onClose()}>
      <DialogContent className="flex max-h-[80dvh] flex-col sm:max-w-xl">
        <DialogHeader>
          <DialogTitle className="font-mono">
            {drill ? (DOMAIN_LABEL[drill.domain] ?? drill.domain) : ""}
          </DialogTitle>
          <DialogDescription>按接口路径拆分的调用次数</DialogDescription>
        </DialogHeader>
        <Tabs
          value={drill?.range ?? "24h"}
          onValueChange={(v) => onRangeChange(v as StatsRange)}
        >
          <TabsList>
            {RANGES.map(([v, l]) => (
              <TabsTrigger key={v} value={v}>
                {l}
              </TabsTrigger>
            ))}
          </TabsList>
        </Tabs>
        <div className="min-h-0 flex-1 overflow-auto rounded-lg border">
          <Table>
            <TableHeader className="sticky top-0 bg-muted">
              <TableRow>
                <TableHead>接口路径</TableHead>
                <TableHead className="text-right">调用</TableHead>
                <TableHead className="w-20 text-right">占比</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {isPending ? (
                <TableRow>
                  <TableCell colSpan={3}>
                    <Skeleton className="h-5" />
                  </TableCell>
                </TableRow>
              ) : isError ? (
                <TableRow>
                  <TableCell
                    colSpan={3}
                    className="py-8 text-center text-sm text-foreground-muted"
                  >
                    {errorText(error)}
                  </TableCell>
                </TableRow>
              ) : data.paths.length === 0 ? (
                <TableRow>
                  <TableCell
                    colSpan={3}
                    className="py-8 text-center text-sm text-foreground-muted"
                  >
                    该时间段暂无调用
                  </TableCell>
                </TableRow>
              ) : (
                data.paths.map((p) => (
                  <TableRow key={p.path}>
                    <TableCell className="font-mono text-sm">
                      {p.path || "/"}
                    </TableCell>
                    <TableCell className="text-right font-mono tabular-nums">
                      {formatNumber(p.count)}
                    </TableCell>
                    <TableCell className="text-right font-mono text-xs text-foreground-muted tabular-nums">
                      {total ? `${((p.count / total) * 100).toFixed(1)}%` : "—"}
                    </TableCell>
                  </TableRow>
                ))
              )}
            </TableBody>
          </Table>
        </div>
      </DialogContent>
    </Dialog>
  )
}
