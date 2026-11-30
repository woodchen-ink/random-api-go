import { useState } from "react"
import { useMutation, useQueryClient } from "@tanstack/react-query"
import { Download, Pencil, Plus, Trash2 } from "lucide-react"
import { toast } from "sonner"

import type { Route } from "./+types/route"
import { ConfirmDialog } from "~/components/confirm-dialog"
import { PageHeader } from "~/components/page-header"
import { Badge } from "~/components/ui/badge"
import { Button } from "~/components/ui/button"
import { Skeleton } from "~/components/ui/skeleton"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "~/components/ui/table"
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from "~/components/ui/tooltip"
import { api, errorText } from "~/lib/api"
import { formatDateTime } from "~/lib/format"
import { useConnections } from "~/lib/hooks/use-connections"
import { queryKeys } from "~/lib/query"
import { adminMeta } from "~/lib/seo"
import type { Connection } from "~/lib/types"
import {
  CONNECTION_KIND_LABEL,
  ConnectionDialog,
  connectionSummary,
} from "./components/connection-dialog"

export const meta: Route.MetaFunction = () => adminMeta("对接配置")

export default function ConnectionsPage() {
  const queryClient = useQueryClient()
  const { data, isPending, isError, error } = useConnections()
  const [editing, setEditing] = useState<Connection | "new" | null>(null)
  const [deleting, setDeleting] = useState<Connection | null>(null)

  const invalidate = () => {
    queryClient.invalidateQueries({ queryKey: queryKeys.connections })
    queryClient.invalidateQueries({ queryKey: queryKeys.endpoints })
  }
  const remove = useMutation({
    mutationFn: (c: Connection) => api.del(`/api/admin/connections/${c.id}`),
    onSuccess: () => {
      toast.success("对接配置已删除")
      setDeleting(null)
      invalidate()
    },
    onError: (e) => toast.error(errorText(e)),
  })
  const importAll = useMutation({
    mutationFn: () =>
      api.post<{ created: number; linked: number }>(
        "/api/admin/connections/import"
      ),
    onSuccess: (r) => {
      toast.success(
        r.linked === 0
          ? "没有可导入的数据源"
          : `新建 ${r.created} 个对接配置，关联 ${r.linked} 个数据源`
      )
      invalidate()
    },
    onError: (e) => toast.error(errorText(e)),
  })

  return (
    <div className="flex h-full min-h-0 flex-col">
      <PageHeader
        title="对接配置"
        description="集中保存兰空图床与 S3 的连接信息；数据源引用后只需填相册 ID 或目录，修改这里会同步到所有引用的数据源"
        actions={
          <>
            <Tooltip>
              <TooltipTrigger asChild>
                <Button
                  variant="outline"
                  onClick={() => importAll.mutate()}
                  disabled={importAll.isPending}
                >
                  <Download />
                  从现有数据源导入
                </Button>
              </TooltipTrigger>
              <TooltipContent>
                把已有兰空 / S3 数据源里的连接信息提取成对接配置，相同的自动合并
              </TooltipContent>
            </Tooltip>
            <Button onClick={() => setEditing("new")}>
              <Plus />
              新建
            </Button>
          </>
        }
      />
      <div className="min-h-0 flex-1 overflow-auto rounded-xl border bg-card shadow-card">
        <Table>
          <TableHeader className="sticky top-0 z-10 bg-muted">
            <TableRow>
              <TableHead>名称</TableHead>
              <TableHead>类型</TableHead>
              <TableHead>连接</TableHead>
              <TableHead>密钥</TableHead>
              <TableHead className="text-right">引用</TableHead>
              <TableHead>更新时间</TableHead>
              <TableHead className="w-20 text-right">操作</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {isPending ? (
              Array.from({ length: 3 }, (_, i) => (
                <TableRow key={i}>
                  <TableCell colSpan={7}>
                    <Skeleton className="h-6" />
                  </TableCell>
                </TableRow>
              ))
            ) : isError ? (
              <TableRow>
                <TableCell
                  colSpan={7}
                  className="py-12 text-center text-sm text-foreground-muted"
                >
                  {errorText(error)}
                </TableCell>
              </TableRow>
            ) : data.length === 0 ? (
              <TableRow>
                <TableCell
                  colSpan={7}
                  className="py-12 text-center text-sm text-foreground-muted"
                >
                  还没有对接配置，可以新建，或从现有数据源一键导入
                </TableCell>
              </TableRow>
            ) : (
              data.map((c) => (
                <TableRow key={c.id}>
                  <TableCell className="font-medium">{c.name}</TableCell>
                  <TableCell>
                    <Badge variant="secondary">
                      {CONNECTION_KIND_LABEL[c.kind]}
                    </Badge>
                  </TableCell>
                  <TableCell className="max-w-72 truncate font-mono text-xs text-foreground-muted">
                    {connectionSummary(c)}
                  </TableCell>
                  <TableCell className="font-mono text-xs text-foreground-subtle">
                    {c.secretHint ?? "—"}
                  </TableCell>
                  <TableCell className="text-right font-mono tabular-nums">
                    {c.usedBy}
                  </TableCell>
                  <TableCell className="text-sm text-foreground-muted">
                    {formatDateTime(c.updatedAt)}
                  </TableCell>
                  <TableCell>
                    <div className="flex justify-end gap-0.5">
                      <Button
                        variant="ghost"
                        size="icon-sm"
                        aria-label="编辑"
                        onClick={() => setEditing(c)}
                      >
                        <Pencil />
                      </Button>
                      <Button
                        variant="ghost"
                        size="icon-sm"
                        aria-label="删除"
                        disabled={c.usedBy > 0}
                        title={
                          c.usedBy > 0 ? "仍有数据源引用，不能删除" : "删除"
                        }
                        onClick={() => setDeleting(c)}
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

      <ConnectionDialog
        connection={editing === "new" ? null : editing}
        open={editing !== null}
        onOpenChange={(o) => !o && setEditing(null)}
        onSaved={invalidate}
      />
      <ConfirmDialog
        open={deleting !== null}
        title="删除对接配置"
        description={<>确定删除「{deleting?.name}」吗？</>}
        pending={remove.isPending}
        onConfirm={() => deleting && remove.mutate(deleting)}
        onOpenChange={(o) => !o && setDeleting(null)}
      />
    </div>
  )
}
