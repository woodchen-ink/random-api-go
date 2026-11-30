import { useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { ArrowLeft, Plus } from "lucide-react"
import { useSearchParams } from "react-router"
import { toast } from "sonner"

import type { Route } from "./+types/route"
import { ConfirmDialog } from "~/components/confirm-dialog"
import { PageHeader } from "~/components/page-header"
import { Button } from "~/components/ui/button"
import { api, errorText } from "~/lib/api"
import { useConnections } from "~/lib/hooks/use-connections"
import { queryKeys } from "~/lib/query"
import { adminMeta } from "~/lib/seo"
import type { DataSource, Endpoint, SourceType } from "~/lib/types"
import { cn } from "~/lib/utils"
import { EndpointDetail } from "./components/endpoint-detail"
import { EndpointDialog } from "./components/endpoint-dialog"
import { EndpointList } from "./components/endpoint-list"
import { SourceDialog } from "./components/source-dialog"

export const meta: Route.MetaFunction = () => adminMeta("API 端点")

export default function EndpointsPage() {
  const queryClient = useQueryClient()
  const [params, setParams] = useSearchParams()
  const {
    data: endpoints,
    isPending,
    isError,
    refetch,
  } = useQuery({
    queryKey: queryKeys.endpoints,
    queryFn: () => api.get<Endpoint[]>("/api/admin/endpoints"),
  })
  const connections = useConnections()

  const [editing, setEditing] = useState<Endpoint | "new" | null>(null)
  const [deleting, setDeleting] = useState<Endpoint | null>(null)
  const [sourceTarget, setSourceTarget] = useState<{
    endpoint: Endpoint
    source: DataSource | null
    type?: SourceType
  } | null>(null)

  // 当前端点记在 URL (?id=), 刷新与分享保持选中; 桌面端未指定时默认第一个, 手机端未指定时显示列表
  const idParam = Number(params.get("id"))
  const explicit = endpoints?.find((e) => e.id === idParam) ?? null
  const selected = explicit ?? endpoints?.[0] ?? null
  const select = (id: number | null) =>
    setParams(
      (p) => {
        if (id === null) p.delete("id")
        else p.set("id", String(id))
        return p
      },
      { replace: id === null }
    )

  const remove = useMutation({
    mutationFn: (id: number) => api.del(`/api/admin/endpoints/${id}`),
    onSuccess: () => {
      toast.success("端点已删除")
      setDeleting(null)
      select(null)
      queryClient.invalidateQueries({ queryKey: queryKeys.endpoints })
    },
    onError: (e) => toast.error(errorText(e)),
  })

  return (
    <div className="flex h-full min-h-0 flex-col">
      <PageHeader
        title="API 端点"
        description="左侧选择端点，右侧直接调整开关与数据源参数；拖动手柄调整首页顺序"
        actions={
          <Button onClick={() => setEditing("new")}>
            <Plus />
            新建端点
          </Button>
        }
      />

      {isError ? (
        <div className="flex flex-1 flex-col items-center justify-center gap-2 text-sm text-foreground-muted">
          端点加载失败
          <Button variant="outline" size="sm" onClick={() => refetch()}>
            重试
          </Button>
        </div>
      ) : (
        <div className="grid min-h-0 flex-1 gap-4 md:grid-cols-[17rem_minmax(0,1fr)]">
          <aside
            className={cn(
              "min-h-0 overflow-y-auto rounded-xl border bg-card shadow-card",
              explicit && "hidden md:block"
            )}
          >
            <EndpointList
              endpoints={endpoints}
              loading={isPending}
              selectedId={selected?.id ?? null}
              onSelect={select}
            />
          </aside>
          <section
            className={cn(
              "min-h-0 overflow-y-auto pb-4",
              !explicit && "hidden md:block"
            )}
          >
            {explicit && (
              <Button
                variant="ghost"
                size="sm"
                className="mb-2 md:hidden"
                onClick={() => select(null)}
              >
                <ArrowLeft />
                全部端点
              </Button>
            )}
            {selected ? (
              <EndpointDetail
                key={selected.id}
                endpoint={selected}
                endpoints={endpoints ?? []}
                connections={connections.data ?? []}
                onEdit={() => setEditing(selected)}
                onDelete={() => setDeleting(selected)}
                onEditSource={(source, type) =>
                  setSourceTarget({ endpoint: selected, source, type })
                }
              />
            ) : (
              !isPending && (
                <div className="flex h-full items-center justify-center text-sm text-foreground-muted">
                  还没有端点，点击右上角「新建端点」开始
                </div>
              )
            )}
          </section>
        </div>
      )}

      <EndpointDialog
        endpoint={editing === "new" ? null : editing}
        open={editing !== null}
        onOpenChange={(open) => !open && setEditing(null)}
      />
      <SourceDialog
        target={sourceTarget}
        endpoints={endpoints ?? []}
        onClose={() => setSourceTarget(null)}
      />
      <ConfirmDialog
        open={deleting !== null}
        title="删除端点"
        description={
          <>
            确定删除「{deleting?.name}
            」吗？该端点下的数据源与专属替换规则会一并删除，且无法恢复。
          </>
        }
        pending={remove.isPending}
        onConfirm={() => deleting && remove.mutate(deleting.id)}
        onOpenChange={(open) => !open && setDeleting(null)}
      />
    </div>
  )
}
