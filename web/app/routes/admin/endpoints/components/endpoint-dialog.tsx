import { useEffect, useState } from "react"
import { useMutation, useQueryClient } from "@tanstack/react-query"
import { toast } from "sonner"

import { Button } from "~/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "~/components/ui/dialog"
import { Input } from "~/components/ui/input"
import { Label } from "~/components/ui/label"
import { Switch } from "~/components/ui/switch"
import { Textarea } from "~/components/ui/textarea"
import { api, errorText } from "~/lib/api"
import { queryKeys } from "~/lib/query"
import type { Endpoint } from "~/lib/types"

const EMPTY = {
  name: "",
  url: "",
  description: "",
  isActive: true,
  showOnHomepage: true,
}

/** 新建 / 编辑端点; endpoint 为 null 表示新建 */
export function EndpointDialog({
  endpoint,
  open,
  onOpenChange,
}: {
  endpoint: Endpoint | null
  open: boolean
  onOpenChange: (open: boolean) => void
}) {
  const queryClient = useQueryClient()
  const [form, setForm] = useState(EMPTY)

  useEffect(() => {
    if (!open) return
    setForm(
      endpoint
        ? {
            name: endpoint.name,
            url: endpoint.url,
            description: endpoint.description,
            isActive: endpoint.isActive,
            showOnHomepage: endpoint.showOnHomepage,
          }
        : EMPTY
    )
  }, [open, endpoint])

  const save = useMutation({
    mutationFn: () =>
      endpoint
        ? api.put(`/api/admin/endpoints/${endpoint.id}`, form)
        : api.post("/api/admin/endpoints", form),
    onSuccess: () => {
      toast.success(endpoint ? "端点已更新" : "端点已创建")
      queryClient.invalidateQueries({ queryKey: queryKeys.endpoints })
      onOpenChange(false)
    },
    onError: (e) => toast.error(errorText(e)),
  })

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>{endpoint ? "编辑端点" : "新建端点"}</DialogTitle>
        </DialogHeader>
        <form
          id="endpoint-form"
          className="space-y-4"
          onSubmit={(e) => {
            e.preventDefault()
            save.mutate()
          }}
        >
          <div className="space-y-1.5">
            <Label htmlFor="ep-name">名称</Label>
            <Input
              id="ep-name"
              value={form.name}
              onChange={(e) => setForm({ ...form, name: e.target.value })}
              required
            />
          </div>
          <div className="space-y-1.5">
            <Label htmlFor="ep-url">路径</Label>
            <div className="flex items-center rounded-md border bg-transparent pl-3 focus-within:ring-2 focus-within:ring-ring">
              <span className="font-mono text-sm text-foreground-subtle">
                /
              </span>
              <Input
                id="ep-url"
                className="border-0 pl-1 font-mono shadow-none focus-visible:ring-0"
                placeholder="pic/anime"
                value={form.url}
                onChange={(e) => setForm({ ...form, url: e.target.value })}
                required
              />
            </div>
            <p className="text-xs text-foreground-subtle">
              字母、数字与 - _ . /，不能以 api、admin、assets 开头
            </p>
          </div>
          <div className="space-y-1.5">
            <Label htmlFor="ep-desc">描述</Label>
            <Textarea
              id="ep-desc"
              rows={2}
              value={form.description}
              onChange={(e) =>
                setForm({ ...form, description: e.target.value })
              }
            />
          </div>
          <div className="flex gap-6">
            <label className="flex items-center gap-2 text-sm">
              <Switch
                checked={form.isActive}
                onCheckedChange={(v) => setForm({ ...form, isActive: v })}
              />
              启用
            </label>
            <label className="flex items-center gap-2 text-sm">
              <Switch
                checked={form.showOnHomepage}
                onCheckedChange={(v) => setForm({ ...form, showOnHomepage: v })}
              />
              在首页展示
            </label>
          </div>
        </form>
        <DialogFooter>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            取消
          </Button>
          <Button type="submit" form="endpoint-form" disabled={save.isPending}>
            {save.isPending ? "保存中…" : "保存"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
