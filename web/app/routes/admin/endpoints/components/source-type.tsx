import { Cloud, Globe, Images, Link2, Shuffle } from "lucide-react"
import type { LucideIcon } from "lucide-react"

import type { SourceType } from "~/lib/types"

export const SOURCE_TYPES: {
  type: SourceType
  label: string
  hint: string
  icon: LucideIcon
}[] = [
  {
    type: "lankong",
    label: "兰空图床",
    hint: "按相册拉取全部图片",
    icon: Images,
  },
  { type: "s3", label: "S3 存储", hint: "按目录列出对象", icon: Cloud },
  { type: "manual", label: "手动链接", hint: "直接粘贴地址列表", icon: Link2 },
  {
    type: "api_get",
    label: "GET 接口",
    hint: "每次实时请求取地址",
    icon: Globe,
  },
  {
    type: "api_post",
    label: "POST 接口",
    hint: "每次实时请求取地址",
    icon: Globe,
  },
  {
    type: "endpoint",
    label: "引用端点",
    hint: "从其它端点里随机取",
    icon: Shuffle,
  },
]

export function SourceTypeIcon({
  type,
  className,
}: {
  type: SourceType
  className?: string
}) {
  const Icon = SOURCE_TYPES.find((t) => t.type === type)?.icon ?? Link2
  return <Icon className={className} />
}

export const REALTIME_TYPES = new Set<SourceType>([
  "api_get",
  "api_post",
  "endpoint",
])
