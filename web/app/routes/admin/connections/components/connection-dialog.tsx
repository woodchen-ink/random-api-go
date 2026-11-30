import { type ReactNode, useEffect, useState } from "react"
import { useMutation } from "@tanstack/react-query"
import { toast } from "sonner"

import { Button } from "~/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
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
import type { Connection, ConnectionConfig, ConnectionKind } from "~/lib/types"

export const CONNECTION_KIND_LABEL: Record<ConnectionKind, string> = {
  lankong: "兰空图床",
  s3: "S3 存储",
}

const EMPTY: ConnectionConfig = {
  apiToken: "",
  baseUrl: "",
  endpoint: "",
  bucketName: "",
  region: "",
  accessKeyId: "",
  secretAccessKey: "",
  listObjectsVersion: "v2",
  usePathStyle: false,
  removeBucket: false,
  customDomain: "",
}

/** 列表里展示的连接摘要 */
export function connectionSummary(c: Connection): string {
  if (c.kind === "lankong")
    return c.config.baseUrl || "https://img.czl.net/api/v1/images"
  return `${c.config.endpoint} / ${c.config.bucketName}`
}

export function ConnectionDialog({
  connection,
  open,
  onOpenChange,
  onSaved,
}: {
  connection: Connection | null
  open: boolean
  onOpenChange: (open: boolean) => void
  onSaved: () => void
}) {
  const [name, setName] = useState("")
  const [kind, setKind] = useState<ConnectionKind>("lankong")
  const [cfg, setCfg] = useState<ConnectionConfig>(EMPTY)

  useEffect(() => {
    if (!open) return
    setName(connection?.name ?? "")
    setKind(connection?.kind ?? "lankong")
    setCfg(connection ? { ...EMPTY, ...connection.config } : EMPTY)
  }, [open, connection])

  const set = <K extends keyof ConnectionConfig>(
    k: K,
    v: ConnectionConfig[K]
  ) => setCfg((c) => ({ ...c, [k]: v }))
  const text = (k: keyof ConnectionConfig) => ({
    value: cfg[k] as string,
    onChange: (e: React.ChangeEvent<HTMLInputElement>) =>
      set(k, e.target.value as never),
  })
  const editing = connection !== null
  const secretPlaceholder =
    editing && connection.secretHint
      ? `留空保持不变 (${connection.secretHint})`
      : undefined

  const save = useMutation({
    mutationFn: () => {
      const body = { name, kind, config: cfg }
      return editing
        ? api.put(`/api/admin/connections/${connection.id}`, body)
        : api.post("/api/admin/connections", body)
    },
    onSuccess: () => {
      toast.success(
        editing && connection.usedBy > 0
          ? `已保存，${connection.usedBy} 个数据源正在重新拉取`
          : "已保存"
      )
      onSaved()
      onOpenChange(false)
    },
    onError: (e) => toast.error(errorText(e)),
  })

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-xl">
        <DialogHeader>
          <DialogTitle>{editing ? "编辑对接配置" : "新建对接配置"}</DialogTitle>
          {editing && connection.usedBy > 0 && (
            <DialogDescription>
              保存后会同步到引用它的 {connection.usedBy} 个数据源，并重新拉取
            </DialogDescription>
          )}
        </DialogHeader>
        <form
          id="connection-form"
          className="space-y-4"
          onSubmit={(e) => {
            e.preventDefault()
            save.mutate()
          }}
        >
          <div className="grid gap-4 sm:grid-cols-[1fr_10rem]">
            <Field label="名称">
              <Input
                required
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder="例如 CZL 图床"
              />
            </Field>
            <Field label="类型">
              <Select
                value={kind}
                onValueChange={(v) => setKind(v as ConnectionKind)}
                disabled={editing}
              >
                <SelectTrigger className="w-full">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="lankong">兰空图床</SelectItem>
                  <SelectItem value="s3">S3 存储</SelectItem>
                </SelectContent>
              </Select>
            </Field>
          </div>

          {kind === "lankong" ? (
            <div className="grid gap-4">
              <Field label="API Token">
                <Input
                  type="password"
                  autoComplete="off"
                  required={!editing}
                  placeholder={secretPlaceholder}
                  {...text("apiToken")}
                />
              </Field>
              <Field
                label="接口地址"
                hint="留空使用 https://img.czl.net/api/v1/images"
              >
                <Input
                  placeholder="https://img.czl.net/api/v1/images"
                  {...text("baseUrl")}
                />
              </Field>
            </div>
          ) : (
            <div className="space-y-4">
              <div className="grid gap-4 sm:grid-cols-2">
                <Field label="端点地址">
                  <Input
                    required
                    placeholder="https://s3.example.com"
                    {...text("endpoint")}
                  />
                </Field>
                <Field label="存储桶">
                  <Input required {...text("bucketName")} />
                </Field>
                <Field label="Access Key ID">
                  <Input required autoComplete="off" {...text("accessKeyId")} />
                </Field>
                <Field label="Secret Access Key">
                  <Input
                    type="password"
                    autoComplete="off"
                    required={!editing}
                    placeholder={secretPlaceholder}
                    {...text("secretAccessKey")}
                  />
                </Field>
                <Field label="地区" hint="留空为 us-east-1">
                  <Input {...text("region")} />
                </Field>
                <Field label="列举接口版本">
                  <Select
                    value={cfg.listObjectsVersion || "v2"}
                    onValueChange={(v) => set("listObjectsVersion", v)}
                  >
                    <SelectTrigger className="w-full">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem value="v2">ListObjectsV2</SelectItem>
                      <SelectItem value="v1">ListObjects (v1)</SelectItem>
                    </SelectContent>
                  </Select>
                </Field>
                <Field
                  label="自定义访问域名"
                  hint="生成的地址使用该域名，可带路径"
                  wide
                >
                  <Input
                    placeholder="https://cdn.example.com"
                    {...text("customDomain")}
                  />
                </Field>
              </div>
              <div className="flex flex-wrap gap-x-6 gap-y-2 text-sm">
                <label className="flex items-center gap-2">
                  <Switch
                    checked={cfg.usePathStyle}
                    onCheckedChange={(v) => set("usePathStyle", v)}
                  />
                  Path-style 访问
                </label>
                <label className="flex items-center gap-2">
                  <Switch
                    checked={cfg.removeBucket}
                    onCheckedChange={(v) => set("removeBucket", v)}
                  />
                  自定义域名路径去掉桶名
                </label>
              </div>
            </div>
          )}
        </form>
        <DialogFooter>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            取消
          </Button>
          <Button
            type="submit"
            form="connection-form"
            disabled={save.isPending}
          >
            {save.isPending ? "保存中…" : "保存"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}

function Field({
  label,
  hint,
  wide,
  children,
}: {
  label: string
  hint?: string
  wide?: boolean
  children: ReactNode
}) {
  return (
    <div className={wide ? "space-y-1.5 sm:col-span-2" : "space-y-1.5"}>
      <Label>{label}</Label>
      {children}
      {hint && <p className="text-xs text-foreground-subtle">{hint}</p>}
    </div>
  )
}
