import { useState } from "react"
import { useMutation, useQueryClient } from "@tanstack/react-query"
import {
  ExternalLink,
  MoreHorizontal,
  Pencil,
  Plus,
  Trash2,
} from "lucide-react"
import { toast } from "sonner"

import { ConfirmDialog } from "~/components/confirm-dialog"
import { Button } from "~/components/ui/button"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "~/components/ui/dropdown-menu"
import { Switch } from "~/components/ui/switch"
import { api, errorText } from "~/lib/api"
import { formatNumber } from "~/lib/format"
import { queryKeys } from "~/lib/query"
import type { Connection, DataSource, Endpoint, SourceType } from "~/lib/types"
import { SourceCard } from "./source-card"
import { REALTIME_TYPES, SOURCE_TYPES } from "./source-type"

/** 右栏: 端点概况 (开关 / 统计) + 数据源卡片 */
export function EndpointDetail({
  endpoint: e,
  endpoints,
  connections,
  onEdit,
  onDelete,
  onEditSource,
}: {
  endpoint: Endpoint
  endpoints: Endpoint[]
  connections: Connection[]
  onEdit: () => void
  onDelete: () => void
  onEditSource: (source: DataSource | null, type?: SourceType) => void
}) {
  const queryClient = useQueryClient()
  const [deleting, setDeleting] = useState<DataSource | null>(null)
  const invalidate = () =>
    queryClient.invalidateQueries({ queryKey: queryKeys.endpoints })

  const patch = useMutation({
    mutationFn: (next: Partial<Endpoint>) =>
      api.put(`/api/admin/endpoints/${e.id}`, {
        name: e.name,
        url: e.url,
        description: e.description,
        isActive: next.isActive ?? e.isActive,
        showOnHomepage: next.showOnHomepage ?? e.showOnHomepage,
      }),
    onSuccess: invalidate,
    onError: (err) => toast.error(errorText(err)),
  })
  const removeSource = useMutation({
    mutationFn: (s: DataSource) => api.del(`/api/admin/data-sources/${s.id}`),
    onSuccess: () => {
      toast.success("数据源已删除")
      setDeleting(null)
      invalidate()
    },
    onError: (err) => toast.error(errorText(err)),
  })

  const active = e.dataSources.filter((s) => s.isActive)
  const resources = active.reduce(
    (n, s) => n + (REALTIME_TYPES.has(s.type) ? 0 : (s.urlCount ?? 0)),
    0
  )
  const realtimeCount = active.filter((s) => REALTIME_TYPES.has(s.type)).length

  return (
    <div className="space-y-4">
      <div className="rounded-xl border bg-card p-4 shadow-card">
        <div className="flex flex-wrap items-start gap-3">
          <div className="min-w-0 flex-1">
            <h2 className="truncate text-lg font-semibold">{e.name}</h2>
            <a
              href={`/${e.url}`}
              target="_blank"
              rel="noopener noreferrer"
              className="inline-flex items-center gap-1 font-mono text-sm text-link hover:underline"
            >
              /{e.url}
              <ExternalLink className="size-3" />
            </a>
            {e.description && (
              <p className="mt-1 text-sm text-foreground-muted">
                {e.description}
              </p>
            )}
          </div>
          <div className="flex items-center gap-4">
            <label className="flex items-center gap-2 text-sm">
              <Switch
                checked={e.isActive}
                disabled={patch.isPending}
                onCheckedChange={(v) => patch.mutate({ isActive: v })}
              />
              启用
            </label>
            <label className="flex items-center gap-2 text-sm">
              <Switch
                checked={e.showOnHomepage}
                disabled={patch.isPending}
                onCheckedChange={(v) => patch.mutate({ showOnHomepage: v })}
              />
              首页展示
            </label>
            <DropdownMenu>
              <DropdownMenuTrigger asChild>
                <Button variant="ghost" size="icon-sm" aria-label="更多操作">
                  <MoreHorizontal />
                </Button>
              </DropdownMenuTrigger>
              <DropdownMenuContent align="end">
                <DropdownMenuItem onClick={onEdit}>
                  <Pencil />
                  编辑名称、路径与描述
                </DropdownMenuItem>
                <DropdownMenuItem variant="destructive" onClick={onDelete}>
                  <Trash2 />
                  删除端点
                </DropdownMenuItem>
              </DropdownMenuContent>
            </DropdownMenu>
          </div>
        </div>
        <dl className="mt-4 grid grid-cols-2 gap-px overflow-hidden rounded-lg border bg-border sm:grid-cols-4">
          <Stat label="今日调用" value={formatNumber(e.todayCalls)} />
          <Stat label="累计调用" value={formatNumber(e.totalCalls)} />
          <Stat
            label="可用资源"
            value={formatNumber(resources)}
            hint={realtimeCount ? `另有 ${realtimeCount} 个实时源` : undefined}
          />
          <Stat
            label="启用数据源"
            value={`${active.length} / ${e.dataSources.length}`}
            warn={active.length === 0}
          />
        </dl>
      </div>

      <div className="flex items-center justify-between">
        <h3 className="text-sm font-semibold">
          数据源
          <span className="ml-2 font-normal text-foreground-subtle">
            每次请求随机选一个，失败自动换下一个
          </span>
        </h3>
        <AddSourceMenu onPick={(t) => onEditSource(null, t)} />
      </div>

      {e.dataSources.length === 0 ? (
        <div className="rounded-xl border border-dashed p-8 text-center text-sm text-foreground-muted">
          还没有数据源，没有数据源的端点无法返回地址
        </div>
      ) : (
        <div className="space-y-3">
          {e.dataSources.map((s) => (
            <SourceCard
              key={s.id}
              source={s}
              endpoints={endpoints}
              connections={connections}
              onEdit={() => onEditSource(s)}
              onDelete={() => setDeleting(s)}
            />
          ))}
        </div>
      )}

      <ConfirmDialog
        open={deleting !== null}
        title="删除数据源"
        description={
          <>确定删除数据源「{deleting?.name}」吗？此操作无法恢复。</>
        }
        pending={removeSource.isPending}
        onConfirm={() => deleting && removeSource.mutate(deleting)}
        onOpenChange={(o) => !o && setDeleting(null)}
      />
    </div>
  )
}

function Stat({
  label,
  value,
  hint,
  warn,
}: {
  label: string
  value: string
  hint?: string
  warn?: boolean
}) {
  return (
    <div className="bg-card px-3 py-2">
      <dt className="text-xs text-foreground-subtle">{label}</dt>
      <dd
        className={
          warn
            ? "font-mono text-base text-warning tabular-nums"
            : "font-mono text-base tabular-nums"
        }
      >
        {value}
      </dd>
      {hint && <dd className="text-[11px] text-foreground-subtle">{hint}</dd>}
    </div>
  )
}

function AddSourceMenu({ onPick }: { onPick: (t: SourceType) => void }) {
  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button size="sm" variant="outline">
          <Plus />
          添加数据源
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" className="w-56">
        <DropdownMenuLabel className="text-xs text-foreground-subtle">
          选择类型
        </DropdownMenuLabel>
        <DropdownMenuSeparator />
        {SOURCE_TYPES.map(({ type, label, hint, icon: Icon }) => (
          <DropdownMenuItem
            key={type}
            onClick={() => onPick(type)}
            className="items-start"
          >
            <Icon className="mt-0.5" />
            <span>
              <span className="block text-sm">{label}</span>
              <span className="block text-xs text-foreground-subtle">
                {hint}
              </span>
            </span>
          </DropdownMenuItem>
        ))}
      </DropdownMenuContent>
    </DropdownMenu>
  )
}
