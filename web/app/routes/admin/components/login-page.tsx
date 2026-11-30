import { useEffect, useState } from "react"
import { Zap } from "lucide-react"

import { Button } from "~/components/ui/button"

const ERROR_TEXT: Record<string, string> = {
  oauth_denied: "已取消授权",
  oauth_state: "登录状态校验失败，请重新登录",
  oauth_failed: "CZL Connect 登录失败，请稍后重试",
  oauth_not_configured:
    "服务端未配置 OAuth 参数 (OAUTH_CLIENT_ID / OAUTH_CLIENT_SECRET)",
  internal: "服务暂时不可用，请稍后重试",
}

export function LoginPage() {
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    const params = new URLSearchParams(window.location.search)
    const code = params.get("error")
    if (code) {
      setError(ERROR_TEXT[code] ?? "登录失败")
      window.history.replaceState(null, "", window.location.pathname)
    }
  }, [])

  return (
    <div className="flex min-h-dvh items-center justify-center bg-background p-4">
      <div className="w-full max-w-sm space-y-6 rounded-xl border bg-card p-8 shadow-card">
        <div className="space-y-3 text-center">
          <span className="mx-auto flex size-10 items-center justify-center rounded-lg bg-primary text-primary-foreground">
            <Zap className="size-5" />
          </span>
          <div>
            <h1 className="text-lg font-semibold">Random API 管理后台</h1>
            <p className="mt-1 text-sm text-foreground-muted">
              使用 CZL Connect 账号登录
            </p>
          </div>
        </div>
        {error && (
          <p className="rounded-md bg-destructive-soft px-3 py-2 text-sm text-destructive">
            {error}
          </p>
        )}
        <Button className="w-full" size="lg" asChild>
          <a href="/api/admin/oauth/login">使用 CZL Connect 登录</a>
        </Button>
      </div>
    </div>
  )
}
