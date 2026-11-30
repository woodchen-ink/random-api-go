import { useEffect, useState } from "react"

import { formatDateTime, formatNumber } from "~/lib/format"
import type { SourceType, SyncProgress } from "~/lib/types"

const SYNC_ERROR_TEXT: Record<string, string> = {
  "data source returned no url": "数据源没有返回任何地址",
}

/** 同步进行中: 进度条 + 当前相册 / 页数 / 已收集数量 / 限流重试倒计时; 上次失败: 一行错误 */
export function SyncStatus({
  progress: p,
  type,
}: {
  progress: SyncProgress
  type: SourceType
}) {
  const now = useNow(p.running)

  if (!p.running) {
    if (!p.error) return null
    return (
      <div
        className="truncate border-b bg-destructive-soft px-4 py-1.5 text-xs text-destructive"
        title={p.error}
      >
        上次同步失败 ({formatDateTime(p.finishedAt)})：
        {SYNC_ERROR_TEXT[p.error] ?? p.error}
      </div>
    )
  }

  const percent =
    p.groupCount > 0 && p.pageCount > 0
      ? ((p.groupIndex - 1 + p.page / p.pageCount) / p.groupCount) * 100
      : null
  const retryIn = p.retryAt
    ? Math.max(0, Math.ceil((Date.parse(p.retryAt) - now) / 1000))
    : null
  const elapsed = p.startedAt
    ? Math.max(0, Math.floor((now - Date.parse(p.startedAt)) / 1000))
    : 0

  return (
    <div className="space-y-1.5 border-b px-4 py-2">
      <div className="h-1 overflow-hidden rounded-full bg-muted">
        {percent === null ? (
          <div className="h-full w-1/3 animate-pulse rounded-full bg-primary/60" />
        ) : (
          <div
            className="h-full rounded-full bg-primary transition-[width] duration-500"
            style={{ width: `${Math.max(2, percent)}%` }}
          />
        )}
      </div>
      <div className="flex items-center gap-2 text-xs text-foreground-muted">
        <span className="min-w-0 flex-1 truncate">
          {describe(p, type)}
          {retryIn !== null && (
            <span className="text-warning">
              {" "}
              · 请求失败，{retryIn} 秒后重试
            </span>
          )}
        </span>
        <span className="shrink-0 font-mono text-foreground-subtle tabular-nums">
          {percent !== null && `${Math.floor(percent)}% · `}
          {formatElapsed(elapsed)}
        </span>
      </div>
    </div>
  )
}

function describe(p: SyncProgress, type: SourceType): string {
  if (type === "lankong") {
    if (p.groupCount === 0) return "正在连接…"
    const album = `相册 ${p.group}${p.groupCount > 1 ? ` (${p.groupIndex}/${p.groupCount})` : ""}`
    const page =
      p.pageCount > 0 ? `第 ${p.page}/${p.pageCount} 页` : "读取第 1 页"
    return `${album} · ${page} · 已收集 ${formatNumber(p.collected)} 条`
  }
  if (type === "s3") {
    if (p.page === 0) return "正在连接…"
    return `已列出 ${p.page} 页 · ${formatNumber(p.collected)} 个文件`
  }
  return "同步中…"
}

function formatElapsed(s: number): string {
  const m = Math.floor(s / 60)
  return `${m}:${String(s % 60).padStart(2, "0")}`
}

/** 进行中每秒刷新一次当前时间, 用于计时与重试倒计时 */
function useNow(active: boolean): number {
  const [now, setNow] = useState(() => Date.now())
  useEffect(() => {
    if (!active) return
    setNow(Date.now())
    const t = setInterval(() => setNow(Date.now()), 1000)
    return () => clearInterval(t)
  }, [active])
  return now
}
