import { useQuery } from "@tanstack/react-query"

import type { Route } from "./+types/route"
import { Markdown } from "~/components/markdown"
import { Skeleton } from "~/components/ui/skeleton"
import { api } from "~/lib/api"
import { queryKeys } from "~/lib/query"
import { homeMeta } from "~/lib/seo"
import type { HomeData } from "~/lib/types"
import { EndpointGrid } from "./components/endpoint-grid"
import { Hero } from "./components/hero"

export const meta: Route.MetaFunction = () => homeMeta()

export default function HomePage() {
  const { data, isPending, isError } = useQuery({
    queryKey: queryKeys.home,
    queryFn: () => api.get<HomeData>("/api/home"),
  })

  return (
    // 整页暗色; 首屏是更深的独立色带 (带网格底纹), 列表区用普通页面底色, 两层拉开
    <div className="dark relative min-h-dvh bg-background text-foreground">
      <Hero data={data} />

      <main
        id="endpoints"
        className="mx-auto max-w-6xl scroll-mt-4 space-y-10 px-4 py-10 sm:px-6"
      >
        <section className="space-y-3">
          <div className="flex items-baseline justify-between gap-4">
            <h2 className="text-lg font-semibold">接口列表</h2>
            {data && (
              <p className="text-xs text-foreground-subtle">
                共 {data.endpoints.length} 个 · 悬停可换图、复制地址
              </p>
            )}
          </div>
          {isPending ? (
            <div className="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4">
              {Array.from({ length: 10 }, (_, i) => (
                <Skeleton key={i} className="h-48 rounded-xl" />
              ))}
            </div>
          ) : isError ? (
            <p className="rounded-xl border bg-card p-8 text-center text-sm text-foreground-muted">
              接口列表加载失败，请稍后刷新重试。
            </p>
          ) : (
            <EndpointGrid endpoints={data.endpoints} />
          )}
        </section>

        {data?.content && (
          <section className="rounded-xl border bg-card p-5 shadow-card sm:p-6">
            <Markdown content={data.content} />
          </section>
        )}
      </main>

      <footer className="border-t py-8 text-center text-xs text-foreground-subtle">
        <a
          href="https://github.com/woodchen-ink/random-api-go"
          className="hover:text-foreground"
          target="_blank"
          rel="noopener noreferrer"
        >
          GitHub
        </a>
        <span className="mx-2">·</span>
        <a href="/admin" className="hover:text-foreground">
          管理后台
        </a>
      </footer>
    </div>
  )
}
