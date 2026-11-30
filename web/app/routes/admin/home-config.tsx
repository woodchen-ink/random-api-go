import { useEffect, useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { toast } from "sonner"

import type { Route } from "./+types/home-config"
import { Markdown } from "~/components/markdown"
import { PageHeader } from "~/components/page-header"
import { Button } from "~/components/ui/button"
import { Skeleton } from "~/components/ui/skeleton"
import { Textarea } from "~/components/ui/textarea"
import { api, errorText } from "~/lib/api"
import { queryKeys } from "~/lib/query"
import { adminMeta } from "~/lib/seo"

export const meta: Route.MetaFunction = () => adminMeta("首页内容")

export default function HomeConfigPage() {
  const queryClient = useQueryClient()
  const { data, isPending } = useQuery({
    queryKey: queryKeys.homeConfig,
    queryFn: () => api.get<{ content: string }>("/api/admin/home-config"),
  })
  const [content, setContent] = useState("")
  useEffect(() => {
    if (data) setContent(data.content)
  }, [data])

  const dirty = data !== undefined && content !== data.content
  const save = useMutation({
    mutationFn: () =>
      api.put<{ content: string }>("/api/admin/home-config", { content }),
    onSuccess: (saved) => {
      toast.success("首页内容已保存")
      queryClient.setQueryData(queryKeys.homeConfig, saved)
      queryClient.invalidateQueries({ queryKey: queryKeys.home })
    },
    onError: (e) => toast.error(errorText(e)),
  })

  return (
    <div className="flex h-full min-h-0 flex-col">
      <PageHeader
        title="首页内容"
        description="显示在首页接口列表下方，支持 Markdown (含表格)"
        actions={
          <Button
            onClick={() => save.mutate()}
            disabled={!dirty || save.isPending}
          >
            {save.isPending ? "保存中…" : "保存"}
          </Button>
        }
      />
      {isPending ? (
        <Skeleton className="flex-1 rounded-xl" />
      ) : (
        <div className="grid min-h-0 flex-1 gap-4 lg:grid-cols-2">
          <Textarea
            className="min-h-80 resize-none bg-card font-mono text-sm lg:h-full"
            value={content}
            onChange={(e) => setContent(e.target.value)}
            placeholder="# 标题"
          />
          <div className="min-h-80 overflow-y-auto rounded-xl border bg-card p-6 shadow-card">
            {content.trim() ? (
              <Markdown content={content} />
            ) : (
              <p className="text-sm text-foreground-subtle">预览区域</p>
            )}
          </div>
        </div>
      )}
    </div>
  )
}
