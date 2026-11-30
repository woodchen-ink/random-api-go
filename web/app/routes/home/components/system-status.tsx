import {
  formatBytes,
  formatDuration,
  formatLatency,
  formatNumber,
} from "~/lib/format"
import type { HomeData } from "~/lib/types"

/** 运行状态: 首屏里一行小字键值, 不单独占区块 */
export function SystemStatus({ data }: { data: HomeData }) {
  const s = data.system
  const items: [string, string][] = [
    ["今日调用", formatNumber(data.todayCallsTotal)],
    ["本次运行", formatDuration(s.uptimeSeconds)],
    ["平均响应", formatLatency(s.averageLatencyMs)],
    ["CPU", `${s.numCpu} 核`],
  ]
  if (s.memoryBytes !== null) items.push(["内存", formatBytes(s.memoryBytes)])

  return (
    <dl className="flex flex-wrap gap-x-5 gap-y-1 text-xs">
      {items.map(([k, v]) => (
        <div key={k} className="flex items-baseline gap-1.5">
          <dt className="text-foreground-subtle">{k}</dt>
          <dd className="font-mono text-foreground-muted tabular-nums">{v}</dd>
        </div>
      ))}
    </dl>
  )
}
