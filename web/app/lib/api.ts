// 统一 HTTP 客户端: 同源 /api, Cookie 会话, 写操作自动带 CSRF 头, 解包 { code, data, msg }

const CODE_OK = 200

/** 已知业务码 → 界面文案; 未登记的码回落通用文案 */
const CODE_TEXT: Record<number, string> = {
  40001: "请求参数有误",
  40101: "登录已失效，请重新登录",
  40301: "页面已过期，请刷新后重试",
  40401: "内容不存在或已被删除",
  40901: "名称或路径已被占用",
  42901: "操作太频繁，请稍后再试",
  50001: "服务暂时不可用",
  50201: "数据源拉取失败，请检查配置",
}

/** 后端英文短语 → 更具体的界面文案 */
const MSG_TEXT: Record<string, string> = {
  "name is required": "请填写名称",
  "url is required": "请填写路径",
  "url may only contain letters, digits, - _ . /":
    "路径只能包含字母、数字和 - _ . /",
  "url uses a reserved prefix": "路径不能以 api、admin、assets 开头",
  "endpoint name or url already exists": "端点名称或路径已存在",
  "config is required": "请填写数据源配置",
  "config does not match data source type": "配置格式与数据源类型不匹配",
  "lankong config requires api_token and album_ids":
    "请填写兰空 Token 和至少一个相册 ID",
  "api config requires an http(s) url": "请填写以 http(s) 开头的接口地址",
  "endpoint config requires endpoint_ids": "请至少选择一个端点",
  "s3 config requires endpoint and bucket_name":
    "请填写 S3 端点地址与存储桶名称",
  "fromUrl is required": "请填写要替换的内容",
  "placeholder domain cannot be blocked": "直接访问与未知来源不能禁用",
  "config key is protected": "该配置项不能删除",
  "connection name already exists": "对接配置名称已存在",
  "connection is used by data sources":
    "还有数据源在引用这个对接配置，不能删除",
  "connection kind does not match data source type":
    "对接配置类型与数据源类型不一致",
  "connection kind cannot be changed": "对接配置的类型不能修改",
  "lankong connection requires api_token": "请填写兰空 API Token",
  "s3 connection requires endpoint, bucket and keys":
    "请填写 S3 端点、存储桶和密钥",
}

export class ApiError extends Error {
  constructor(
    public code: number,
    public status: number,
    public rawMsg: string
  ) {
    super(`${MSG_TEXT[rawMsg] ?? CODE_TEXT[code] ?? "请求失败"} (${code})`)
  }
}

/** 界面展示用的错误文案, 总带数字码 */
export function errorText(e: unknown): string {
  if (e instanceof ApiError) return e.message
  return "网络异常，请检查连接后重试 (0)"
}

function csrfToken(): string {
  const m = document.cookie.match(/(?:^|;\s*)csrf_token=([^;]*)/)
  return m ? decodeURIComponent(m[1]) : ""
}

type Method = "GET" | "POST" | "PUT" | "DELETE"

export async function request<T>(
  method: Method,
  path: string,
  body?: unknown
): Promise<T> {
  const headers: Record<string, string> = { Accept: "application/json" }
  if (body !== undefined) headers["Content-Type"] = "application/json"
  if (method !== "GET") headers["X-CSRF-Token"] = csrfToken()

  let res: Response
  try {
    res = await fetch(path, {
      method,
      headers,
      credentials: "same-origin",
      body: body === undefined ? undefined : JSON.stringify(body),
    })
  } catch {
    throw new ApiError(0, 0, "network")
  }

  let payload: { code?: number; data?: T; msg?: string } = {}
  try {
    payload = await res.json()
  } catch {
    throw new ApiError(res.status === 429 ? 42901 : 50001, res.status, "")
  }
  if (payload.code !== CODE_OK) {
    throw new ApiError(payload.code ?? 50001, res.status, payload.msg ?? "")
  }
  return payload.data as T
}

export const api = {
  get: <T>(path: string) => request<T>("GET", path),
  post: <T>(path: string, body?: unknown) =>
    request<T>("POST", path, body ?? {}),
  put: <T>(path: string, body?: unknown) => request<T>("PUT", path, body ?? {}),
  del: <T>(path: string) => request<T>("DELETE", path),
}
