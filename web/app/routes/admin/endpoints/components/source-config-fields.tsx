import type { ReactNode } from "react"

import { Checkbox } from "~/components/ui/checkbox"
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
import { Textarea } from "~/components/ui/textarea"
import type { Connection, Endpoint, SourceType } from "~/lib/types"

/**
 * 各类型配置的编辑草稿, 所有类型共用一份 (切换类型时已填字段不丢);
 * 提交时按类型序列化成旧版同款 JSON (snake_case 键), 与已有数据兼容
 */
export interface ConfigDraft {
  /** 兰空 / S3 引用的对接配置; null 为手动填写连接信息 */
  connectionId: number | null
  manualText: string
  apiToken: string
  albumIds: string
  baseUrl: string
  url: string
  method: string
  headersText: string
  body: string
  urlField: string
  endpointIds: number[]
  s3Endpoint: string
  bucketName: string
  region: string
  accessKeyId: string
  secretAccessKey: string
  listObjectsVersion: string
  usePathStyle: boolean
  removeBucket: boolean
  customDomain: string
  folderPath: string
  includeSubfolders: boolean
  fileExtensions: string
}

const EMPTY: ConfigDraft = {
  connectionId: null,
  manualText: "",
  apiToken: "",
  albumIds: "",
  baseUrl: "",
  url: "",
  method: "GET",
  headersText: "",
  body: "",
  urlField: "url",
  endpointIds: [],
  s3Endpoint: "",
  bucketName: "",
  region: "",
  accessKeyId: "",
  secretAccessKey: "",
  listObjectsVersion: "v2",
  usePathStyle: false,
  removeBucket: false,
  customDomain: "",
  folderPath: "",
  includeSubfolders: true,
  fileExtensions: "",
}

const splitList = (s: string) =>
  s
    .split(/[\s,，]+/)
    .map((x) => x.trim())
    .filter(Boolean)

type Json = Record<string, unknown>
const str = (v: unknown) => (typeof v === "string" ? v : "")

export function draftFromConfig(type: SourceType, raw: string): ConfigDraft {
  const d: ConfigDraft = {
    ...EMPTY,
    method: type === "api_post" ? "POST" : "GET",
  }
  let c: Json = {}
  try {
    const parsed = JSON.parse(raw)
    if (parsed && typeof parsed === "object") c = parsed as Json
  } catch {
    // 手动类型允许纯文本逐行
    if (type === "manual") d.manualText = raw
    return d
  }
  d.connectionId = typeof c.connection_id === "number" ? c.connection_id : null
  if (Array.isArray(c.urls))
    d.manualText = (c.urls as unknown[]).map(str).join("\n")
  d.apiToken = str(c.api_token)
  d.albumIds = Array.isArray(c.album_ids)
    ? (c.album_ids as unknown[]).map(String).join(", ")
    : ""
  d.baseUrl = str(c.base_url)
  d.url = str(c.url)
  d.method = str(c.method) || d.method
  d.headersText =
    c.headers && typeof c.headers === "object"
      ? Object.entries(c.headers as Json)
          .map(([k, v]) => `${k}: ${str(v)}`)
          .join("\n")
      : ""
  d.body = str(c.body)
  d.urlField = str(c.url_field) || "url"
  d.endpointIds = Array.isArray(c.endpoint_ids)
    ? (c.endpoint_ids as unknown[]).map(Number).filter(Number.isFinite)
    : []
  d.s3Endpoint = str(c.endpoint)
  d.bucketName = str(c.bucket_name)
  d.region = str(c.region)
  d.accessKeyId = str(c.access_key_id)
  d.secretAccessKey = str(c.secret_access_key)
  d.listObjectsVersion = str(c.list_objects_version) || "v2"
  d.usePathStyle = c.use_path_style === true
  d.removeBucket = c.remove_bucket === true
  d.customDomain = str(c.custom_domain)
  d.folderPath = str(c.folder_path)
  d.includeSubfolders = c.include_subfolders !== false
  d.fileExtensions = Array.isArray(c.file_extensions)
    ? (c.file_extensions as unknown[]).map(str).join(", ")
    : ""
  return d
}

export function draftToConfig(type: SourceType, d: ConfigDraft): string {
  switch (type) {
    case "manual":
      return JSON.stringify({
        urls: d.manualText
          .split("\n")
          .map((l) => l.trim())
          .filter((l) => l && !l.startsWith("#")),
      })
    case "lankong":
      if (d.connectionId !== null)
        return JSON.stringify({
          connection_id: d.connectionId,
          album_ids: splitList(d.albumIds),
        })
      return JSON.stringify({
        api_token: d.apiToken.trim(),
        album_ids: splitList(d.albumIds),
        base_url: d.baseUrl.trim(),
      })
    case "api_get":
    case "api_post": {
      const headers: Record<string, string> = {}
      for (const line of d.headersText.split("\n")) {
        const i = line.indexOf(":")
        if (i > 0) headers[line.slice(0, i).trim()] = line.slice(i + 1).trim()
      }
      return JSON.stringify({
        url: d.url.trim(),
        method: type === "api_post" ? "POST" : "GET",
        headers,
        body: type === "api_post" ? d.body : "",
        url_field: d.urlField.trim(),
      })
    }
    case "endpoint":
      return JSON.stringify({ endpoint_ids: d.endpointIds })
    case "s3":
      if (d.connectionId !== null)
        return JSON.stringify({
          connection_id: d.connectionId,
          folder_path: d.folderPath.trim(),
          include_subfolders: d.includeSubfolders,
          file_extensions: splitList(d.fileExtensions),
        })
      return JSON.stringify({
        endpoint: d.s3Endpoint.trim(),
        bucket_name: d.bucketName.trim(),
        region: d.region.trim(),
        access_key_id: d.accessKeyId.trim(),
        secret_access_key: d.secretAccessKey.trim(),
        list_objects_version: d.listObjectsVersion,
        use_path_style: d.usePathStyle,
        remove_bucket: d.removeBucket,
        custom_domain: d.customDomain.trim(),
        folder_path: d.folderPath.trim(),
        include_subfolders: d.includeSubfolders,
        file_extensions: splitList(d.fileExtensions),
      })
  }
}

export function ConfigFields({
  type,
  draft: d,
  onChange,
  endpoints,
  connections,
}: {
  type: SourceType
  draft: ConfigDraft
  onChange: (d: ConfigDraft) => void
  endpoints: Endpoint[]
  connections: Connection[]
}) {
  const set = <K extends keyof ConfigDraft>(k: K, v: ConfigDraft[K]) =>
    onChange({ ...d, [k]: v })
  const text = (k: keyof ConfigDraft) => ({
    value: d[k] as string,
    onChange: (e: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement>) =>
      set(k, e.target.value as never),
  })

  switch (type) {
    case "manual":
      return (
        <Field label="地址列表" hint="每行一个地址，# 开头的行视为注释">
          <Textarea
            rows={10}
            className="font-mono text-xs"
            placeholder="https://example.com/a.jpg"
            {...text("manualText")}
          />
        </Field>
      )
    case "lankong":
      return (
        <div className="space-y-4">
          <ConnectionPicker
            kind="lankong"
            draft={d}
            onChange={onChange}
            connections={connections}
          />
          {d.connectionId !== null ? (
            <Field label="相册 ID" hint="多个用逗号或空格分隔">
              <Input required placeholder="12, 18" {...text("albumIds")} />
            </Field>
          ) : (
            <Grid>
              <Field label="API Token" wide>
                <Input
                  type="password"
                  autoComplete="off"
                  required
                  {...text("apiToken")}
                />
              </Field>
              <Field label="相册 ID" hint="多个用逗号或空格分隔">
                <Input required placeholder="12, 18" {...text("albumIds")} />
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
            </Grid>
          )}
        </div>
      )
    case "api_get":
    case "api_post":
      return (
        <Grid>
          <Field label="接口地址" wide>
            <Input
              type="url"
              required
              placeholder="https://api.example.com/random"
              {...text("url")}
            />
          </Field>
          <Field label="URL 字段路径" hint="如 data.url；途经数组会逐项展开">
            <Input className="font-mono" {...text("urlField")} />
          </Field>
          <Field label="请求头" hint="每行一个，格式 Key: Value">
            <Textarea
              rows={3}
              className="font-mono text-xs"
              {...text("headersText")}
            />
          </Field>
          {type === "api_post" && (
            <Field label="请求体 (JSON)" wide>
              <Textarea
                rows={4}
                className="font-mono text-xs"
                {...text("body")}
              />
            </Field>
          )}
        </Grid>
      )
    case "endpoint":
      return (
        <Field
          label="引用的端点"
          hint="每次随机选中其中一个端点，再取它的随机地址"
        >
          <div className="grid max-h-64 gap-1 overflow-y-auto rounded-md border p-2 sm:grid-cols-2">
            {endpoints.length === 0 && (
              <p className="p-2 text-sm text-foreground-muted">
                没有可引用的其它端点
              </p>
            )}
            {endpoints.map((e) => (
              <label
                key={e.id}
                className="flex items-center gap-2 rounded px-2 py-1.5 text-sm hover:bg-accent"
              >
                <Checkbox
                  checked={d.endpointIds.includes(e.id)}
                  onCheckedChange={(v) =>
                    set(
                      "endpointIds",
                      v
                        ? [...d.endpointIds, e.id]
                        : d.endpointIds.filter((id) => id !== e.id)
                    )
                  }
                />
                <span className="truncate">{e.name}</span>
                <span className="truncate font-mono text-xs text-foreground-subtle">
                  /{e.url}
                </span>
              </label>
            ))}
          </div>
        </Field>
      )
    case "s3":
      if (d.connectionId !== null)
        return (
          <div className="space-y-4">
            <ConnectionPicker
              kind="s3"
              draft={d}
              onChange={onChange}
              connections={connections}
            />
            <Grid>
              <Field label="目录" hint="如 /img，留空为整个存储桶">
                <Input {...text("folderPath")} />
              </Field>
              <Field label="文件后缀" hint="如 jpg, png, webp；留空不过滤">
                <Input {...text("fileExtensions")} />
              </Field>
            </Grid>
            <Toggle
              label="包含子目录"
              checked={d.includeSubfolders}
              onChange={(v) => set("includeSubfolders", v)}
            />
          </div>
        )
      return (
        <div className="space-y-4">
          <ConnectionPicker
            kind="s3"
            draft={d}
            onChange={onChange}
            connections={connections}
          />
          <Grid>
            <Field label="端点地址">
              <Input
                required
                placeholder="https://s3.example.com"
                {...text("s3Endpoint")}
              />
            </Field>
            <Field label="存储桶">
              <Input required {...text("bucketName")} />
            </Field>
            <Field label="Access Key ID">
              <Input autoComplete="off" {...text("accessKeyId")} />
            </Field>
            <Field label="Secret Access Key">
              <Input
                type="password"
                autoComplete="off"
                {...text("secretAccessKey")}
              />
            </Field>
            <Field label="地区" hint="留空为 us-east-1">
              <Input {...text("region")} />
            </Field>
            <Field label="列举接口版本">
              <Select
                value={d.listObjectsVersion}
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
            <Field label="目录" hint="如 /img，留空为整个存储桶">
              <Input {...text("folderPath")} />
            </Field>
            <Field label="文件后缀" hint="如 jpg, png, webp；留空不过滤">
              <Input {...text("fileExtensions")} />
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
          </Grid>
          <div className="flex flex-wrap gap-x-6 gap-y-2 text-sm">
            <Toggle
              label="包含子目录"
              checked={d.includeSubfolders}
              onChange={(v) => set("includeSubfolders", v)}
            />
            <Toggle
              label="Path-style 访问"
              checked={d.usePathStyle}
              onChange={(v) => set("usePathStyle", v)}
            />
            <Toggle
              label="自定义域名路径去掉桶名"
              checked={d.removeBucket}
              onChange={(v) => set("removeBucket", v)}
            />
          </div>
        </div>
      )
  }
}

function Grid({ children }: { children: ReactNode }) {
  return <div className="grid gap-4 sm:grid-cols-2">{children}</div>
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

function Toggle({
  label,
  checked,
  onChange,
}: {
  label: string
  checked: boolean
  onChange: (v: boolean) => void
}) {
  return (
    <label className="flex items-center gap-2">
      <Switch checked={checked} onCheckedChange={onChange} />
      {label}
    </label>
  )
}

const MANUAL = "manual"

/** 兰空 / S3 选择引用哪个对接配置; 选「手动填写」则在表单里直接填连接信息 */
function ConnectionPicker({
  kind,
  draft,
  onChange,
  connections,
}: {
  kind: "lankong" | "s3"
  draft: ConfigDraft
  onChange: (d: ConfigDraft) => void
  connections: Connection[]
}) {
  const options = connections.filter((c) => c.kind === kind)
  const value =
    draft.connectionId === null ? MANUAL : String(draft.connectionId)
  return (
    <Field
      label="对接配置"
      hint={
        options.length === 0
          ? "还没有该类型的对接配置，可在「对接配置」页新建"
          : undefined
      }
    >
      <Select
        value={value}
        onValueChange={(v) =>
          onChange({ ...draft, connectionId: v === MANUAL ? null : Number(v) })
        }
      >
        <SelectTrigger className="w-full">
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          {options.map((c) => (
            <SelectItem key={c.id} value={String(c.id)}>
              {c.name}
            </SelectItem>
          ))}
          <SelectItem value={MANUAL}>手动填写连接信息</SelectItem>
        </SelectContent>
      </Select>
    </Field>
  )
}
