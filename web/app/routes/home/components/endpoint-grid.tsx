import { useState } from "react"
import {
  Check,
  Copy,
  ExternalLink,
  ImageOff,
  Play,
  Shuffle,
} from "lucide-react"
import { toast } from "sonner"

import { copyText } from "~/lib/clipboard"
import { formatNumber } from "~/lib/format"
import type { HomeData } from "~/lib/types"
import { cn } from "~/lib/utils"

type HomeEndpoint = HomeData["endpoints"][number]

const isVideo = (url: string) => /video|mp4|movie/i.test(url)

/** 图墙: 每个接口一张实时缩略图, 图上只放悬停操作, 名称与统计放在图下说明区 */
export function EndpointGrid({ endpoints }: { endpoints: HomeEndpoint[] }) {
  if (endpoints.length === 0) {
    return (
      <p className="rounded-xl border bg-card p-8 text-center text-sm text-foreground-muted">
        暂无公开接口
      </p>
    )
  }
  return (
    <div className="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4">
      {endpoints.map((e) => (
        <Tile key={e.url} endpoint={e} />
      ))}
    </div>
  )
}

function Tile({ endpoint: e }: { endpoint: HomeEndpoint }) {
  const [nonce, setNonce] = useState(0)
  const [loaded, setLoaded] = useState(false)
  const [failed, setFailed] = useState(false)
  const [copied, setCopied] = useState(false)
  const video = isVideo(e.url)

  const handleShuffle = () => {
    setLoaded(false)
    setFailed(false)
    setNonce((n) => n + 1)
  }
  const handleCopy = async () => {
    try {
      await copyText(`${window.location.origin}/${e.url}`)
      setCopied(true)
      setTimeout(() => setCopied(false), 1500)
    } catch {
      toast.error("复制失败，请手动复制")
    }
  }

  return (
    <div
      className="group overflow-hidden rounded-xl border bg-card transition-colors hover:border-foreground-subtle"
      title={e.description || e.name}
    >
      <div className="relative aspect-[16/10] overflow-hidden bg-muted">
        {video ? (
          <div className="flex size-full flex-col items-center justify-center gap-1.5 text-foreground-subtle">
            <span className="flex size-10 items-center justify-center rounded-full border">
              <Play className="size-4 translate-x-px" />
            </span>
            <span className="text-xs">视频接口</span>
          </div>
        ) : failed ? (
          <div className="flex size-full items-center justify-center text-foreground-subtle">
            <ImageOff className="size-6" />
          </div>
        ) : (
          <img
            key={nonce}
            src={`/${e.url}?n=${nonce}`}
            alt={e.name}
            loading="lazy"
            onLoad={() => setLoaded(true)}
            onError={() => setFailed(true)}
            className={cn(
              "size-full object-cover transition-[opacity,transform] duration-300 group-hover:scale-105",
              loaded ? "opacity-100" : "opacity-0"
            )}
          />
        )}
        {!video && !loaded && !failed && (
          <div className="absolute inset-0 animate-pulse bg-muted" />
        )}

        <div className="absolute top-2 right-2 flex gap-1.5 opacity-0 transition-opacity group-focus-within:opacity-100 group-hover:opacity-100 [@media(hover:none)]:opacity-100">
          {!video && (
            <TileButton
              label="换一张"
              onClick={handleShuffle}
              icon={<Shuffle />}
            />
          )}
          <TileButton
            label="复制地址"
            onClick={handleCopy}
            icon={copied ? <Check /> : <Copy />}
          />
          <a
            href={`/${e.url}`}
            target="_blank"
            rel="noopener noreferrer"
            aria-label="打开"
            title="打开"
            className="flex size-9 items-center justify-center rounded-lg bg-black/60 text-white backdrop-blur-sm hover:bg-black/80 [&_svg]:size-4.5"
          >
            <ExternalLink />
          </a>
        </div>
      </div>

      <div className="space-y-1 px-3 py-2.5">
        <div className="flex items-baseline justify-between gap-2">
          <span className="truncate text-sm font-medium">{e.name}</span>
          <span className="shrink-0 truncate font-mono text-[11px] text-foreground-subtle">
            /{e.url}
          </span>
        </div>
        <div className="flex gap-3 text-[11px] text-foreground-subtle">
          <span>
            今日{" "}
            <b className="font-mono font-medium text-foreground-muted tabular-nums">
              {formatNumber(e.todayCalls)}
            </b>
          </span>
          <span>
            累计{" "}
            <b className="font-mono font-medium text-foreground-muted tabular-nums">
              {formatNumber(e.totalCalls)}
            </b>
          </span>
          <span>
            资源{" "}
            <b className="font-mono font-medium text-foreground-muted tabular-nums">
              {formatNumber(e.totalUrls)}
            </b>
          </span>
        </div>
      </div>
    </div>
  )
}

function TileButton({
  label,
  icon,
  onClick,
}: {
  label: string
  icon: React.ReactNode
  onClick: () => void
}) {
  return (
    <button
      type="button"
      aria-label={label}
      title={label}
      onClick={onClick}
      className="flex size-9 items-center justify-center rounded-lg bg-black/60 text-white backdrop-blur-sm hover:bg-black/80 [&_svg]:size-4.5"
    >
      {icon}
    </button>
  )
}
