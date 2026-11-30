import { useEffect, useState } from "react"

/** 已稳定运行时长, 每秒刷新; 首屏渲染为空, 挂载后才计算, 避免水合不一致 */
export function ServiceClock({ since }: { since: string }) {
  const [now, setNow] = useState<number | null>(null)
  useEffect(() => {
    setNow(Date.now())
    const t = setInterval(() => setNow(Date.now()), 1000)
    return () => clearInterval(t)
  }, [])

  const start = new Date(since).getTime()
  if (now === null || Number.isNaN(start)) return null
  const s = Math.max(0, Math.floor((now - start) / 1000))
  const parts = [
    [Math.floor(s / 86400), "天"],
    [Math.floor((s % 86400) / 3600), "时"],
    [Math.floor((s % 3600) / 60), "分"],
    [s % 60, "秒"],
  ] as const

  return (
    <div className="text-sm text-foreground-muted">
      已稳定运行{" "}
      {parts.map(([v, unit]) => (
        <span key={unit}>
          <span className="font-mono text-foreground tabular-nums">
            {String(v).padStart(2, "0")}
          </span>
          {unit}
        </span>
      ))}
    </div>
  )
}
