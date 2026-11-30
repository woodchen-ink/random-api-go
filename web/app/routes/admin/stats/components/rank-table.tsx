import { Skeleton } from "~/components/ui/skeleton"
import { Switch } from "~/components/ui/switch"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "~/components/ui/table"
import { formatNumber } from "~/lib/format"
import type { DomainCount } from "~/lib/types"

export const DOMAIN_LABEL: Record<string, string> = {
  direct: "直接访问",
  unknown: "未知来源",
}

/** Top 30 排行; 点行看路径明细, 行尾开关切换黑名单 (占位来源不可禁用) */
export function RankTable({
  rows,
  loading,
  onPick,
  onToggleBlock,
}: {
  rows: DomainCount[] | undefined
  loading: boolean
  onPick: (domain: string) => void
  onToggleBlock: (domain: string, blocked: boolean) => void
}) {
  return (
    <div className="h-full overflow-auto rounded-xl border bg-card shadow-card">
      <Table>
        <TableHeader className="sticky top-0 z-10 bg-muted">
          <TableRow>
            <TableHead className="w-12">#</TableHead>
            <TableHead>来源域名</TableHead>
            <TableHead className="text-right">调用次数</TableHead>
            <TableHead className="w-20 text-center">禁用</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {loading ? (
            Array.from({ length: 8 }, (_, i) => (
              <TableRow key={i}>
                <TableCell colSpan={4}>
                  <Skeleton className="h-5" />
                </TableCell>
              </TableRow>
            ))
          ) : !rows || rows.length === 0 ? (
            <TableRow>
              <TableCell
                colSpan={4}
                className="py-12 text-center text-sm text-foreground-muted"
              >
                该时间段暂无调用
              </TableCell>
            </TableRow>
          ) : (
            rows.map((r, i) => (
              <TableRow
                key={r.domain}
                className="cursor-pointer"
                onClick={() => onPick(r.domain)}
              >
                <TableCell className="font-mono text-xs text-foreground-subtle">
                  {i + 1}
                </TableCell>
                <TableCell>
                  <span
                    className={
                      DOMAIN_LABEL[r.domain]
                        ? "text-foreground-muted"
                        : "font-mono text-sm"
                    }
                  >
                    {DOMAIN_LABEL[r.domain] ?? r.domain}
                  </span>
                  {r.isBlocked && (
                    <span className="ml-2 text-xs text-destructive">
                      已禁用
                    </span>
                  )}
                </TableCell>
                <TableCell className="text-right font-mono tabular-nums">
                  {formatNumber(r.count)}
                </TableCell>
                <TableCell
                  className="text-center"
                  onClick={(e) => e.stopPropagation()}
                >
                  <Switch
                    checked={r.isBlocked}
                    disabled={!r.blockable}
                    onCheckedChange={(v) => onToggleBlock(r.domain, v)}
                    aria-label="禁用此来源"
                  />
                </TableCell>
              </TableRow>
            ))
          )}
        </TableBody>
      </Table>
    </div>
  )
}
