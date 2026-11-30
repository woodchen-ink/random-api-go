import { useEffect, useState } from "react"
import { ArrowDown, RefreshCw, Zap } from "lucide-react"

import { Button } from "~/components/ui/button"
import type { HomeData } from "~/lib/types"
import { ServiceClock } from "./service-clock"
import { SystemStatus } from "./system-status"

/** 首屏: 比页面更深的独立色带 + 网格底纹; 左侧价值陈述, 右侧用真实接口出图作为视觉锚点 */
export function Hero({ data }: { data: HomeData | undefined }) {
  const preview =
    data?.endpoints.find((e) => /pic|img|image/i.test(e.url)) ?? null
  const [origin, setOrigin] = useState("")
  const [nonce, setNonce] = useState(0)
  useEffect(() => setOrigin(window.location.origin), [])

  const snippet = `<img src="${origin || "https://your.domain"}/${preview?.url ?? "pic/all"}" />`

  return (
    <div className="relative flex min-h-svh flex-col overflow-hidden border-b bg-background-subtle">
      <div
        aria-hidden
        className="pointer-events-none absolute inset-0 bg-[linear-gradient(var(--border)_1px,transparent_1px),linear-gradient(90deg,var(--border)_1px,transparent_1px)] bg-[size:48px_48px] opacity-50"
      />
      <header className="relative z-10 mx-auto flex w-full max-w-6xl items-center justify-between px-4 py-4 sm:px-6">
        <a href="/" className="flex items-center gap-2 text-sm font-semibold">
          <span className="flex size-7 items-center justify-center rounded-md bg-primary text-primary-foreground">
            <Zap className="size-4" />
          </span>
          Random API
        </a>
        <a
          href="/admin"
          className="text-sm text-foreground-muted hover:text-foreground"
        >
          管理后台
        </a>
      </header>

      <div className="relative z-10 mx-auto grid w-full max-w-6xl flex-1 content-center items-center gap-10 px-4 py-10 sm:px-6 lg:grid-cols-[1.1fr_1fr] lg:gap-14">
        <div className="space-y-6">
          <h1 className="text-4xl leading-tight font-semibold tracking-tight sm:text-5xl lg:text-[3.5rem] lg:whitespace-nowrap">
            随机图片与视频接口
            <span className="mt-2 block text-foreground-subtle">
              一行代码接入
            </span>
          </h1>
          <p className="max-w-lg text-base leading-7 text-foreground-muted">
            每次请求返回一张不同的图片或视频，直接用在 &lt;img&gt;、CSS
            背景或播放器里。数据源统一托管，地址长期稳定。
          </p>
          <pre className="max-w-lg overflow-x-auto rounded-lg border bg-card px-4 py-3 font-mono text-xs text-foreground-muted">
            {snippet}
          </pre>
          <div className="flex flex-wrap items-center gap-4">
            <Button size="lg" asChild>
              <a href="#endpoints">
                查看全部接口
                <ArrowDown />
              </a>
            </Button>
            {data?.serviceStartTime && (
              <ServiceClock since={data.serviceStartTime} />
            )}
          </div>
          {data && <SystemStatus data={data} />}
        </div>

        <div className="relative mx-auto w-full max-w-lg lg:max-w-none">
          <div className="aspect-[4/3] overflow-hidden rounded-2xl border bg-card shadow-2xl shadow-black/40">
            {preview ? (
              <img
                key={nonce}
                src={`/${preview.url}?hero=${nonce}`}
                alt={`${preview.name} 随机示例`}
                className="size-full object-cover"
              />
            ) : (
              <div className="size-full animate-pulse bg-muted" />
            )}
          </div>
          {preview && (
            <div className="mt-2 flex items-center justify-between text-xs text-foreground-subtle">
              <span className="font-mono">/{preview.url}</span>
              <Button
                variant="ghost"
                size="sm"
                onClick={() => setNonce((n) => n + 1)}
              >
                <RefreshCw />
                换一张
              </Button>
            </div>
          )}
        </div>
      </div>
      <a
        href="#endpoints"
        className="relative z-10 mx-auto mb-6 flex flex-col items-center gap-1 text-xs text-foreground-subtle transition-colors hover:text-foreground"
      >
        向下浏览全部接口
        <ArrowDown className="size-4 animate-bounce" />
      </a>
    </div>
  )
}
