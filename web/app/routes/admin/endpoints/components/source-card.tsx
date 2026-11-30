import { type ReactNode, useEffect, useMemo, useRef, useState } from "react"
import { useMutation, useQueryClient } from "@tanstack/react-query"
import { MoreHorizontal, Pencil, Plug, RefreshCw, Trash2 } from "lucide-react"
import { toast } from "sonner"

import { Button } from "~/components/ui/button"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "~/components/ui/dropdown-menu"
import { Input } from "~/components/ui/input"
import { Switch } from "~/components/ui/switch"
import { Textarea } from "~/components/ui/textarea"
import { api, errorText } from "~/lib/api"
import { SOURCE_TYPE_LABEL, formatDateTime, formatNumber } from "~/lib/format"
import { useSyncProgress } from "~/lib/hooks/use-sync-progress"
import { queryKeys } from "~/lib/query"
import type { Connection, DataSource, Endpoint } from "~/lib/types"
import { cn } from "~/lib/utils"
import {
  type ConfigDraft,
  draftFromConfig,
  draftToConfig,
} from "./source-config-fields"
import { REALTIME_TYPES, SourceTypeIcon } from "./source-type"
import { SyncStatus } from "./sync-status"

/**
 * 单个数据源卡片: 头部启停 / 同步 / 更多, 主体直接编辑该类型最常改的参数
 * (相册 ID、目录与后缀、地址列表、接口地址、引用的端点), 有改动时出现保存;
 * 同步在后台进行, 卡片轮询进度并显示 (含定时 / 保存后触发的同步)
 */
export function SourceCard({
  source: s,
  endpoints,
  connections,
  onEdit,
  onDelete,
}: {
  source: DataSource
  endpoints: Endpoint[]
  connections: Connection[]
  onEdit: () => void
  onDelete: () => void
}) {
  const queryClient = useQueryClient()
  const original = useMemo(
    () => draftFromConfig(s.type, s.config),
    [s.type, s.config]
  )
  const [draft, setDraft] = useState<ConfigDraft>(original)
  useEffect(() => setDraft(original), [original])
  const dirty = draftToConfig(s.type, draft) !== draftToConfig(s.type, original)
  const realtime = REALTIME_TYPES.has(s.type)
  const connection = connections.find((c) => c.id === s.connectionId)

  const invalidate = () =>
    queryClient.invalidateQueries({ queryKey: queryKeys.endpoints })
  const save = useMutation({
    mutationFn: (body: { config?: string; isActive?: boolean }) =>
      api.put(`/api/admin/data-sources/${s.id}`, {
        name: s.name,
        type: s.type,
        config: body.config ?? s.config,
        isActive: body.isActive ?? s.isActive,
      }),
    onSuccess: (_, body) => {
      if (body.config !== undefined)
        toast.success(realtime ? "已保存" : "已保存，正在重新拉取")
      invalidate()
    },
    onError: (e) => toast.error(errorText(e)),
  })
  const { data: progressList } = useSyncProgress()
  const progress = progressList?.find((p) => p.sourceId === s.id)
  const syncing = progress?.running ?? false
  // 手动点了同步才在结束时弹提示; 定时 / 保存后的同步只刷新卡片
  const manual = useRef(false)
  const wasSyncing = useRef(syncing)
  useEffect(() => {
    if (wasSyncing.current && !syncing && progress) {
      invalidate()
      if (manual.current) {
        if (progress.error) toast.error(`「${s.name}」同步失败`)
        else
          toast.success(
            `「${s.name}」同步完成，共 ${formatNumber(progress.urlCount ?? 0)} 条`
          )
      }
      manual.current = false
    }
    wasSyncing.current = syncing
  })

  const sync = useMutation({
    mutationFn: () =>
      api.post<DataSource>(`/api/admin/data-sources/${s.id}/sync`),
    onSuccess: () => {
      manual.current = true
      queryClient.invalidateQueries({ queryKey: queryKeys.syncProgress })
    },
    onError: (e) => toast.error(errorText(e)),
  })

  return (
    <div
      className={cn(
        "rounded-xl border bg-card shadow-card",
        !s.isActive && "opacity-60"
      )}
    >
      <div className="flex items-center gap-3 border-b px-4 py-2.5">
        <span className="flex size-8 shrink-0 items-center justify-center rounded-lg bg-muted text-foreground-muted">
          <SourceTypeIcon type={s.type} className="size-4" />
        </span>
        <div className="min-w-0 flex-1">
          <div className="truncate text-sm font-medium">{s.name}</div>
          <div className="flex items-center gap-1.5 text-xs text-foreground-subtle">
            <span>{SOURCE_TYPE_LABEL[s.type] ?? s.type}</span>
            {connection && (
              <span className="flex items-center gap-1 truncate">
                · <Plug className="size-3" />
                {connection.name}
              </span>
            )}
          </div>
        </div>
        <Meta source={s} realtime={realtime} />
        <Switch
          checked={s.isActive}
          disabled={save.isPending}
          onCheckedChange={(v) => save.mutate({ isActive: v })}
          aria-label="启用数据源"
        />
        {!realtime && (
          <Button
            variant="ghost"
            size="icon-sm"
            aria-label="立即同步"
            title="立即同步"
            disabled={sync.isPending || syncing}
            onClick={() => sync.mutate()}
          >
            <RefreshCw
              className={sync.isPending || syncing ? "animate-spin" : undefined}
            />
          </Button>
        )}
        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <Button variant="ghost" size="icon-sm" aria-label="更多操作">
              <MoreHorizontal />
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end">
            <DropdownMenuItem onClick={onEdit}>
              <Pencil />
              编辑名称与完整配置
            </DropdownMenuItem>
            <DropdownMenuItem variant="destructive" onClick={onDelete}>
              <Trash2 />
              删除
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      </div>

      {!realtime && progress && (
        <SyncStatus progress={progress} type={s.type} />
      )}

      <div className="space-y-3 px-4 py-3">
        <QuickFields
          source={s}
          draft={draft}
          onChange={setDraft}
          endpoints={endpoints}
        />
        {dirty && (
          <div className="flex justify-end gap-2">
            <Button
              variant="ghost"
              size="sm"
              onClick={() => setDraft(original)}
            >
              撤销
            </Button>
            <Button
              size="sm"
              disabled={save.isPending}
              onClick={() =>
                save.mutate({ config: draftToConfig(s.type, draft) })
              }
            >
              {save.isPending ? "保存中…" : "保存"}
            </Button>
          </div>
        )}
      </div>
    </div>
  )
}

function Meta({
  source: s,
  realtime,
}: {
  source: DataSource
  realtime: boolean
}) {
  if (realtime)
    return (
      <span className="hidden text-xs text-foreground-subtle sm:block">
        实时获取
      </span>
    )
  const notLoaded = s.isActive && s.urlCount === null
  return (
    <div className="hidden text-right sm:block">
      <div
        className={cn(
          "font-mono text-sm tabular-nums",
          notLoaded && "text-warning"
        )}
      >
        {notLoaded ? "未加载" : `${formatNumber(s.urlCount ?? 0)} 条`}
      </div>
      <div className="text-[11px] text-foreground-subtle">
        {s.lastSync ? `同步于 ${formatDateTime(s.lastSync)}` : "未同步"}
      </div>
    </div>
  )
}

function QuickFields({
  source: s,
  draft: d,
  onChange,
  endpoints,
}: {
  source: DataSource
  draft: ConfigDraft
  onChange: (d: ConfigDraft) => void
  endpoints: Endpoint[]
}) {
  const set = <K extends keyof ConfigDraft>(k: K, v: ConfigDraft[K]) =>
    onChange({ ...d, [k]: v })
  const text = (k: keyof ConfigDraft) => ({
    value: d[k] as string,
    onChange: (e: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement>) =>
      set(k, e.target.value as never),
  })

  switch (s.type) {
    case "lankong":
      return (
        <Row label="相册 ID">
          <Input
            className="h-8 font-mono"
            placeholder="多个用逗号分隔，如 12, 18"
            {...text("albumIds")}
          />
        </Row>
      )
    case "s3":
      return (
        <div className="grid gap-3 sm:grid-cols-[1fr_1fr_auto] sm:items-center">
          <Row label="目录">
            <Input
              className="h-8 font-mono"
              placeholder="/ (整个存储桶)"
              {...text("folderPath")}
            />
          </Row>
          <Row label="后缀">
            <Input
              className="h-8 font-mono"
              placeholder="不过滤"
              {...text("fileExtensions")}
            />
          </Row>
          <label className="flex items-center gap-2 text-xs text-foreground-muted">
            <Switch
              checked={d.includeSubfolders}
              onCheckedChange={(v) => set("includeSubfolders", v)}
            />
            含子目录
          </label>
        </div>
      )
    case "manual": {
      const lines = d.manualText
        .split("\n")
        .filter((l) => l.trim() && !l.trim().startsWith("#")).length
      return (
        <div className="space-y-1">
          <Textarea
            className="max-h-48 min-h-20 font-mono text-xs"
            placeholder="每行一个地址，# 开头为注释"
            {...text("manualText")}
          />
          <p className="text-right text-[11px] text-foreground-subtle">
            {lines} 条地址
          </p>
        </div>
      )
    }
    case "api_get":
    case "api_post":
      return (
        <div className="grid gap-3 sm:grid-cols-[1fr_12rem]">
          <Row label="接口">
            <Input
              className="h-8 font-mono text-xs"
              placeholder="https://"
              {...text("url")}
            />
          </Row>
          <Row label="字段">
            <Input
              className="h-8 font-mono text-xs"
              placeholder="data.url"
              {...text("urlField")}
            />
          </Row>
        </div>
      )
    case "endpoint": {
      const candidates = endpoints.filter((e) => e.id !== s.endpointId)
      return (
        <Row label="引用">
          <div className="flex flex-wrap gap-1.5">
            {candidates.map((e) => {
              const on = d.endpointIds.includes(e.id)
              return (
                <button
                  key={e.id}
                  type="button"
                  onClick={() =>
                    set(
                      "endpointIds",
                      on
                        ? d.endpointIds.filter((id) => id !== e.id)
                        : [...d.endpointIds, e.id]
                    )
                  }
                  className={cn(
                    "rounded-full border px-2.5 py-0.5 text-xs transition-colors",
                    on
                      ? "border-primary bg-primary text-primary-foreground"
                      : "text-foreground-muted hover:bg-accent"
                  )}
                >
                  {e.name}
                </button>
              )
            })}
          </div>
        </Row>
      )
    }
  }
}

function Row({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div className="flex items-start gap-3">
      <span className="w-12 shrink-0 pt-1.5 text-xs text-foreground-subtle">
        {label}
      </span>
      <div className="min-w-0 flex-1">{children}</div>
    </div>
  )
}
