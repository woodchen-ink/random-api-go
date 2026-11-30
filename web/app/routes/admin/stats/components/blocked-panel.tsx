import { useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { toast } from "sonner"

import { Button } from "~/components/ui/button"
import { Input } from "~/components/ui/input"
import { Skeleton } from "~/components/ui/skeleton"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "~/components/ui/table"
import { api, errorText } from "~/lib/api"
import { formatDate } from "~/lib/format"
import { queryKeys } from "~/lib/query"
import type { BlockedDomain } from "~/lib/types"

/** Referer 黑名单: 命中的来源请求随机接口直接返回 403 */
export function BlockedPanel({ onChanged }: { onChanged: () => void }) {
  const queryClient = useQueryClient()
  const [domain, setDomain] = useState("")
  const [reason, setReason] = useState("")
  const { data, isPending } = useQuery({
    queryKey: queryKeys.blocked,
    queryFn: () => api.get<BlockedDomain[]>("/api/admin/blocked-domains"),
  })

  const setBlocked = useMutation({
    mutationFn: (v: { domain: string; blocked: boolean; reason?: string }) =>
      api.put("/api/admin/domain-stats/block", v),
    onSuccess: (_, v) => {
      toast.success(v.blocked ? `已禁用 ${v.domain}` : `已解除 ${v.domain}`)
      if (v.blocked) {
        setDomain("")
        setReason("")
      }
      queryClient.invalidateQueries({ queryKey: queryKeys.blocked })
      onChanged()
    },
    onError: (e) => toast.error(errorText(e)),
  })

  return (
    <div className="flex h-full min-h-0 flex-col gap-3">
      <form
        className="flex flex-col gap-2 sm:flex-row"
        onSubmit={(e) => {
          e.preventDefault()
          const d = domain.trim().toLowerCase()
          if (d)
            setBlocked.mutate({
              domain: d,
              blocked: true,
              reason: reason.trim(),
            })
        }}
      >
        <Input
          className="sm:max-w-xs"
          placeholder="来源域名，如 evil.example.com"
          value={domain}
          onChange={(e) => setDomain(e.target.value)}
        />
        <Input
          className="sm:max-w-xs"
          placeholder="备注 (可选)"
          value={reason}
          onChange={(e) => setReason(e.target.value)}
        />
        <Button type="submit" disabled={!domain.trim() || setBlocked.isPending}>
          加入黑名单
        </Button>
      </form>
      <div className="min-h-0 flex-1 overflow-auto rounded-xl border bg-card shadow-card">
        <Table>
          <TableHeader className="sticky top-0 bg-muted">
            <TableRow>
              <TableHead>域名</TableHead>
              <TableHead>备注</TableHead>
              <TableHead className="w-28">加入时间</TableHead>
              <TableHead className="w-20 text-right">操作</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {isPending ? (
              <TableRow>
                <TableCell colSpan={4}>
                  <Skeleton className="h-5" />
                </TableCell>
              </TableRow>
            ) : !data || data.length === 0 ? (
              <TableRow>
                <TableCell
                  colSpan={4}
                  className="py-12 text-center text-sm text-foreground-muted"
                >
                  黑名单为空
                </TableCell>
              </TableRow>
            ) : (
              data.map((b) => (
                <TableRow key={b.id}>
                  <TableCell className="font-mono text-sm">
                    {b.domain}
                  </TableCell>
                  <TableCell className="text-sm text-foreground-muted">
                    {b.reason || "—"}
                  </TableCell>
                  <TableCell className="text-sm text-foreground-muted">
                    {formatDate(b.createdAt)}
                  </TableCell>
                  <TableCell className="text-right">
                    <Button
                      variant="ghost"
                      size="sm"
                      onClick={() =>
                        setBlocked.mutate({ domain: b.domain, blocked: false })
                      }
                    >
                      解除
                    </Button>
                  </TableCell>
                </TableRow>
              ))
            )}
          </TableBody>
        </Table>
      </div>
    </div>
  )
}
