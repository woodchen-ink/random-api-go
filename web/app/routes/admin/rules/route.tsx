import { useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { ArrowRight, Pencil, Plus, Trash2 } from "lucide-react"
import { toast } from "sonner"

import type { Route } from "./+types/route"
import { ConfirmDialog } from "~/components/confirm-dialog"
import { PageHeader } from "~/components/page-header"
import { Badge } from "~/components/ui/badge"
import { Button } from "~/components/ui/button"
import { Skeleton } from "~/components/ui/skeleton"
import { Switch } from "~/components/ui/switch"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "~/components/ui/table"
import { api, errorText } from "~/lib/api"
import { queryKeys } from "~/lib/query"
import { adminMeta } from "~/lib/seo"
import type { Endpoint, UrlRule } from "~/lib/types"
import { RuleDialog } from "./components/rule-dialog"

export const meta: Route.MetaFunction = () => adminMeta("URL 替换规则")

export default function RulesPage() {
  const queryClient = useQueryClient()
  const rules = useQuery({
    queryKey: queryKeys.rules,
    queryFn: () => api.get<UrlRule[]>("/api/admin/url-replace-rules"),
  })
  const endpoints = useQuery({
    queryKey: queryKeys.endpoints,
    queryFn: () => api.get<Endpoint[]>("/api/admin/endpoints"),
  })
  const [editing, setEditing] = useState<UrlRule | "new" | null>(null)
  const [deleting, setDeleting] = useState<UrlRule | null>(null)

  const invalidate = () =>
    queryClient.invalidateQueries({ queryKey: queryKeys.rules })
  const toggle = useMutation({
    mutationFn: (r: UrlRule) =>
      api.put(`/api/admin/url-replace-rules/${r.id}`, {
        name: r.name,
        endpointId: r.endpointId,
        fromUrl: r.fromUrl,
        toUrl: r.toUrl,
        isActive: !r.isActive,
      }),
    onSuccess: invalidate,
    onError: (e) => toast.error(errorText(e)),
  })
  const remove = useMutation({
    mutationFn: (r: UrlRule) => api.del(`/api/admin/url-replace-rules/${r.id}`),
    onSuccess: () => {
      toast.success("规则已删除")
      setDeleting(null)
      invalidate()
    },
    onError: (e) => toast.error(errorText(e)),
  })

  return (
    <div className="flex h-full min-h-0 flex-col">
      <PageHeader
        title="URL 替换规则"
        description="返回地址前做文本替换，常用于把源站域名换成 CDN；先应用端点专属规则，再应用全局规则"
        actions={
          <Button onClick={() => setEditing("new")}>
            <Plus />
            新建规则
          </Button>
        }
      />
      <div className="min-h-0 flex-1 overflow-auto rounded-xl border bg-card shadow-card">
        <Table>
          <TableHeader className="sticky top-0 z-10 bg-muted">
            <TableRow>
              <TableHead>名称</TableHead>
              <TableHead>作用范围</TableHead>
              <TableHead>替换</TableHead>
              <TableHead>启用</TableHead>
              <TableHead className="w-20 text-right">操作</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {rules.isPending ? (
              Array.from({ length: 4 }, (_, i) => (
                <TableRow key={i}>
                  <TableCell colSpan={5}>
                    <Skeleton className="h-6" />
                  </TableCell>
                </TableRow>
              ))
            ) : rules.isError ? (
              <TableRow>
                <TableCell
                  colSpan={5}
                  className="py-12 text-center text-sm text-foreground-muted"
                >
                  {errorText(rules.error)}
                </TableCell>
              </TableRow>
            ) : rules.data.length === 0 ? (
              <TableRow>
                <TableCell
                  colSpan={5}
                  className="py-12 text-center text-sm text-foreground-muted"
                >
                  暂无替换规则
                </TableCell>
              </TableRow>
            ) : (
              rules.data.map((r) => (
                <TableRow key={r.id}>
                  <TableCell className="font-medium">{r.name}</TableCell>
                  <TableCell>
                    {r.endpointId === null ? (
                      <Badge variant="secondary">全局</Badge>
                    ) : (
                      <span className="text-sm text-foreground-muted">
                        {r.endpointName ?? `端点 #${r.endpointId} (已删除)`}
                      </span>
                    )}
                  </TableCell>
                  <TableCell className="max-w-md">
                    <div className="flex items-center gap-2 font-mono text-xs">
                      <span className="truncate">{r.fromUrl}</span>
                      <ArrowRight className="size-3.5 shrink-0 text-foreground-subtle" />
                      <span className="truncate text-foreground-muted">
                        {r.toUrl || "(删除)"}
                      </span>
                    </div>
                  </TableCell>
                  <TableCell>
                    <Switch
                      checked={r.isActive}
                      disabled={toggle.isPending}
                      onCheckedChange={() => toggle.mutate(r)}
                      aria-label="启用规则"
                    />
                  </TableCell>
                  <TableCell>
                    <div className="flex justify-end gap-0.5">
                      <Button
                        variant="ghost"
                        size="icon-sm"
                        aria-label="编辑"
                        onClick={() => setEditing(r)}
                      >
                        <Pencil />
                      </Button>
                      <Button
                        variant="ghost"
                        size="icon-sm"
                        aria-label="删除"
                        onClick={() => setDeleting(r)}
                      >
                        <Trash2 />
                      </Button>
                    </div>
                  </TableCell>
                </TableRow>
              ))
            )}
          </TableBody>
        </Table>
      </div>

      <RuleDialog
        rule={editing === "new" ? null : editing}
        endpoints={endpoints.data ?? []}
        open={editing !== null}
        onOpenChange={(o) => !o && setEditing(null)}
      />
      <ConfirmDialog
        open={deleting !== null}
        title="删除规则"
        description={<>确定删除规则「{deleting?.name}」吗？</>}
        pending={remove.isPending}
        onConfirm={() => deleting && remove.mutate(deleting)}
        onOpenChange={(o) => !o && setDeleting(null)}
      />
    </div>
  )
}
