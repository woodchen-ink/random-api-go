import { useState } from "react"
import { useMutation, useQueryClient } from "@tanstack/react-query"
import { toast } from "sonner"

import { Button } from "~/components/ui/button"
import { Input } from "~/components/ui/input"
import { Label } from "~/components/ui/label"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "~/components/ui/select"
import { Switch } from "~/components/ui/switch"
import { api, errorText } from "~/lib/api"
import { SOURCE_TYPE_LABEL } from "~/lib/format"
import { queryKeys } from "~/lib/query"
import { useConnections } from "~/lib/hooks/use-connections"
import type { DataSource, Endpoint, SourceType } from "~/lib/types"
import {
  type ConfigDraft,
  ConfigFields,
  draftFromConfig,
  draftToConfig,
} from "./source-config-fields"

const TYPES: SourceType[] = [
  "manual",
  "lankong",
  "s3",
  "api_get",
  "api_post",
  "endpoint",
]

export function SourceForm({
  endpointId,
  source,
  endpoints,
  initialType = "manual",
  onDone,
  onCancel,
}: {
  endpointId: number
  source: DataSource | null
  endpoints: Endpoint[]
  /** 新建时预选的类型 */
  initialType?: SourceType
  onDone: () => void
  onCancel: () => void
}) {
  const [name, setName] = useState(
    source?.name ?? SOURCE_TYPE_LABEL[initialType] ?? ""
  )
  const [type, setType] = useState<SourceType>(source?.type ?? initialType)
  const [isActive, setIsActive] = useState(source?.isActive ?? true)
  const queryClient = useQueryClient()
  const connections = useConnections()
  const [draft, setDraft] = useState<ConfigDraft>(() => {
    const d = draftFromConfig(source?.type ?? initialType, source?.config ?? "")
    // 新建兰空 / S3 时默认引用第一个同类型对接配置
    if (!source)
      d.connectionId =
        connections.data?.find((c) => c.kind === initialType)?.id ?? null
    return d
  })

  const handleTypeChange = (t: SourceType) => {
    setType(t)
    // 切换类型时保留同一份草稿里已填的字段; GET / POST 互切只改 method; 对接配置按类型区分, 新类型默认取第一个
    const first = connections.data?.find((c) => c.kind === t)
    setDraft((d) => ({
      ...d,
      method: t === "api_post" ? "POST" : "GET",
      connectionId: first?.id ?? null,
    }))
  }

  const save = useMutation({
    mutationFn: () => {
      const body = { name, type, isActive, config: draftToConfig(type, draft) }
      return source
        ? api.put(`/api/admin/data-sources/${source.id}`, body)
        : api.post(`/api/admin/endpoints/${endpointId}/data-sources`, body)
    },
    onSuccess: () => {
      toast.success(source ? "数据源已更新" : "数据源已添加，正在后台加载")
      queryClient.invalidateQueries({ queryKey: queryKeys.endpoints })
      queryClient.invalidateQueries({ queryKey: queryKeys.connections })
      onDone()
    },
    onError: (e) => toast.error(errorText(e)),
  })

  return (
    <form
      className="flex min-h-0 flex-1 flex-col"
      onSubmit={(e) => {
        e.preventDefault()
        save.mutate()
      }}
    >
      <div className="min-h-0 flex-1 space-y-4 overflow-y-auto px-0.5 pb-1">
        <div className="grid gap-4 sm:grid-cols-[1fr_12rem_auto] sm:items-end">
          <div className="space-y-1.5">
            <Label htmlFor="ds-name">名称</Label>
            <Input
              id="ds-name"
              value={name}
              onChange={(e) => setName(e.target.value)}
              required
            />
          </div>
          <div className="space-y-1.5">
            <Label>类型</Label>
            <Select
              value={type}
              onValueChange={(v) => handleTypeChange(v as SourceType)}
            >
              <SelectTrigger className="w-full">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {TYPES.map((t) => (
                  <SelectItem key={t} value={t}>
                    {SOURCE_TYPE_LABEL[t]}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>
          <label className="flex h-8 items-center gap-2 text-sm">
            <Switch checked={isActive} onCheckedChange={setIsActive} />
            启用
          </label>
        </div>
        <ConfigFields
          type={type}
          draft={draft}
          onChange={setDraft}
          endpoints={endpoints}
          connections={connections.data ?? []}
        />
      </div>
      <div className="flex justify-end gap-2 border-t pt-4">
        <Button type="button" variant="outline" onClick={onCancel}>
          取消
        </Button>
        <Button type="submit" disabled={save.isPending}>
          {save.isPending ? "保存中…" : "保存"}
        </Button>
      </div>
    </form>
  )
}
