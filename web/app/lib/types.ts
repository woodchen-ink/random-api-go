export type SourceType =
  "lankong" | "manual" | "api_get" | "api_post" | "endpoint" | "s3"

export interface DataSource {
  id: number
  endpointId: number
  name: string
  type: SourceType
  /** JSON 字符串, 键名沿用旧版 (snake_case), 原样存库 */
  config: string
  /** 引用的对接配置; 引用时 config 不含连接字段 */
  connectionId: number | null
  isActive: boolean
  lastSync: string | null
  createdAt: string | null
  updatedAt: string | null
  /** 已缓存的 URL 数; 实时类型或尚未拉取为 null */
  urlCount: number | null
}

/** 列表型数据源最近一次拉取的进度; running 为 false 时 urlCount / error 二选一 */
export interface SyncProgress {
  sourceId: number
  running: boolean
  startedAt: string | null
  finishedAt: string | null
  /** 兰空当前相册 ID 与序号 (从 1 开始); S3 / 手动为空 */
  group: string
  groupIndex: number
  groupCount: number
  /** 当前分组已完成页数与总页数; 总页数未知 (S3) 为 0 */
  page: number
  pageCount: number
  collected: number
  retryAt: string | null
  urlCount: number | null
  error: string
}

export interface Endpoint {
  id: number
  name: string
  url: string
  description: string
  isActive: boolean
  showOnHomepage: boolean
  sortOrder: number
  createdAt: string | null
  updatedAt: string | null
  dataSources: DataSource[]
  todayCalls: number
  totalCalls: number
}

export interface UrlRule {
  id: number
  endpointId: number | null
  endpointName: string | null
  name: string
  fromUrl: string
  toUrl: string
  isActive: boolean
  createdAt: string | null
  updatedAt: string | null
}

export interface SessionUser {
  id: number
  username: string
  nickname: string
  avatar: string
}

export interface HomeData {
  content: string
  serviceStartTime: string | null
  todayCallsTotal: number
  system: {
    startedAt: string
    uptimeSeconds: number
    numCpu: number
    activeTasks: number
    averageLatencyMs: number
    memoryBytes: number | null
  }
  endpoints: {
    name: string
    url: string
    description: string
    todayCalls: number
    totalCalls: number
    totalUrls: number
  }[]
}

export interface DomainCount {
  domain: string
  count: number
  isBlocked: boolean
  blockable: boolean
}

export interface DomainStats {
  summary: { today: number; week: number; month: number; total: number }
  top24Hours: DomainCount[]
  top7Days: DomainCount[]
  top30Days: DomainCount[]
  topTotal: DomainCount[]
}

export type StatsRange = "24h" | "7d" | "30d" | "total"

export interface PathCount {
  path: string
  count: number
}

export interface DailyPoint {
  date: string
  count: number
}

export interface BlockedDomain {
  id: number
  domain: string
  reason: string
  createdAt: string | null
}

export type ConnectionKind = "lankong" | "s3"

export interface ConnectionConfig {
  apiToken: string
  baseUrl: string
  endpoint: string
  bucketName: string
  region: string
  accessKeyId: string
  secretAccessKey: string
  listObjectsVersion: string
  usePathStyle: boolean
  removeBucket: boolean
  customDomain: string
}

export interface Connection {
  id: number
  name: string
  kind: ConnectionKind
  /** 密钥字段恒为空; 编辑时留空即沿用原值 */
  config: ConnectionConfig
  secretHint: string | null
  usedBy: number
  updatedAt: string | null
}
