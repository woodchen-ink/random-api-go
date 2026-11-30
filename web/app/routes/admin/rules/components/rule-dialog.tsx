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
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "~/components/ui/select"
import { Switch } from "~/components/ui/switch"
import { api, errorText } from "~/lib/api"
import { queryKeys } from "~/lib/query"
import type { Endpoint, UrlRule } from "~/lib/types"

const GLOBAL = "global"

export function RuleDialog({
  rule,
  endpoints,
  open,
  onOpenChange,
}: {
  rule: UrlRule | null
  endpoints: Endpoint[]
  open: boolean
  onOpenChange: (open: boolean) => void
}) {
  const queryClient = useQueryClient()
  const [form, setForm] = useState({
    name: "",
    scope: GLOBAL,
    fromUrl: "",
    toUrl: "",
    isActive: true,
  })

  useEffect(() => {
    if (!open) return
    setForm({
      name: rule?.name ?? "",
      scope: rule?.endpointId ? String(rule.endpointId) : GLOBAL,
      fromUrl: rule?.fromUrl ?? "",
      toUrl: rule?.toUrl ?? "",
      isActive: rule?.isActive ?? true,
    })
  }, [open, rule])

  const save = useMutation({
    mutationFn: () => {
      const body = {
        name: form.name,
        endpointId: form.scope === GLOBAL ? null : Number(form.scope),
        fromUrl: form.fromUrl,
        toUrl: form.toUrl,
        isActive: form.isActive,
      }
      return rule
        ? api.put(`/api/admin/url-replace-rules/${rule.id}`, body)
        : api.post("/api/admin/url-replace-rules", body)
    },
    onSuccess: () => {
      toast.success(rule ? "规则已更新" : "规则已创建")
      queryClient.invalidateQueries({ queryKey: queryKeys.rules })
      onOpenChange(false)
    },
    onError: (e) => toast.error(errorText(e)),
  })

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>{rule ? "编辑规则" : "新建规则"}</DialogTitle>
        </DialogHeader>
        <form
          id="rule-form"
          className="space-y-4"
          onSubmit={(e) => {
            e.preventDefault()
            save.mutate()
          }}
        >
          <div className="grid gap-4 sm:grid-cols-2">
            <div className="space-y-1.5">
              <Label htmlFor="rule-name">名称</Label>
              <Input
                id="rule-name"
                required
                value={form.name}
                onChange={(e) => setForm({ ...form, name: e.target.value })}
              />
            </div>
            <div className="space-y-1.5">
              <Label>作用范围</Label>
              <Select
                value={form.scope}
                onValueChange={(v) => setForm({ ...form, scope: v })}
              >
                <SelectTrigger className="w-full">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value={GLOBAL}>全局 (所有端点)</SelectItem>
                  {endpoints.map((e) => (
                    <SelectItem key={e.id} value={String(e.id)}>
                      {e.name}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
          </div>
          <div className="space-y-1.5">
            <Label htmlFor="rule-from">查找</Label>
            <Input
              id="rule-from"
              required
              className="font-mono"
              placeholder="https://origin.example.com/"
              value={form.fromUrl}
              onChange={(e) => setForm({ ...form, fromUrl: e.target.value })}
            />
          </div>
          <div className="space-y-1.5">
            <Label htmlFor="rule-to">替换为</Label>
            <Input
              id="rule-to"
              className="font-mono"
              placeholder="https://cdn.example.com/"
              value={form.toUrl}
              onChange={(e) => setForm({ ...form, toUrl: e.target.value })}
            />
          </div>
          <label className="flex items-center gap-2 text-sm">
            <Switch
              checked={form.isActive}
              onCheckedChange={(v) => setForm({ ...form, isActive: v })}
            />
            启用
          </label>
        </form>
        <DialogFooter>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            取消
          </Button>
          <Button type="submit" form="rule-form" disabled={save.isPending}>
            {save.isPending ? "保存中…" : "保存"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
