import { useState } from "react"
import { useQueryClient } from "@tanstack/react-query"
import {
  BarChart3,
  FileText,
  Home,
  LogOut,
  Menu,
  Plug,
  Replace,
  Server,
  Zap,
} from "lucide-react"
import { NavLink, Outlet } from "react-router"
import { toast } from "sonner"

import { Button } from "~/components/ui/button"
import {
  Sheet,
  SheetContent,
  SheetTitle,
  SheetTrigger,
} from "~/components/ui/sheet"
import { api, errorText } from "~/lib/api"
import { useSession } from "~/lib/hooks/use-session"
import { queryKeys } from "~/lib/query"
import type { SessionUser } from "~/lib/types"
import { cn } from "~/lib/utils"
import { LoginPage } from "./components/login-page"
import { ThemeToggle } from "./components/theme-toggle"

const NAV = [
  { to: "/admin", label: "API 端点", icon: Server, end: true },
  { to: "/admin/connections", label: "对接配置", icon: Plug, end: false },
  { to: "/admin/rules", label: "URL 替换规则", icon: Replace, end: false },
  { to: "/admin/stats", label: "来源统计", icon: BarChart3, end: false },
  { to: "/admin/home", label: "首页内容", icon: FileText, end: false },
]

export default function AdminLayout() {
  const { data: user, isPending } = useSession()

  if (isPending) {
    return (
      <div className="flex min-h-dvh items-center justify-center">
        <div className="size-6 animate-spin rounded-full border-2 border-border border-t-foreground" />
      </div>
    )
  }
  if (!user) return <LoginPage />

  return (
    <div className="flex h-dvh overflow-hidden">
      <aside className="hidden w-56 shrink-0 flex-col border-r bg-background-subtle md:flex">
        <SidebarBody user={user} />
      </aside>
      <div className="flex min-w-0 flex-1 flex-col">
        <MobileBar user={user} />
        <main className="min-h-0 flex-1 overflow-y-auto overscroll-contain p-4 sm:p-6">
          <Outlet />
        </main>
      </div>
    </div>
  )
}

function SidebarBody({
  user,
  onNavigate,
}: {
  user: SessionUser
  onNavigate?: () => void
}) {
  const queryClient = useQueryClient()
  const handleLogout = async () => {
    try {
      await api.post("/api/admin/logout")
      queryClient.setQueryData(queryKeys.session, null)
    } catch (e) {
      toast.error(errorText(e))
    }
  }

  return (
    <div className="flex h-full flex-col gap-4 p-3">
      <a
        href="/"
        className="flex items-center gap-2 px-2 py-1 text-sm font-semibold"
      >
        <span className="flex size-6 items-center justify-center rounded-md bg-primary text-primary-foreground">
          <Zap className="size-3.5" />
        </span>
        Random API
      </a>
      <nav className="flex flex-col gap-0.5">
        {NAV.map(({ to, label, icon: Icon, end }) => (
          <NavLink
            key={to}
            to={to}
            end={end}
            onClick={onNavigate}
            className={({ isActive }) =>
              cn(
                "flex items-center gap-2 rounded-md px-2 py-1.5 text-sm text-foreground-muted transition-colors hover:bg-accent hover:text-foreground",
                isActive &&
                  "bg-brand-soft font-medium text-brand-strong hover:bg-brand-soft hover:text-brand-strong"
              )
            }
          >
            <Icon className="size-4" />
            {label}
          </NavLink>
        ))}
        <a
          href="/"
          target="_blank"
          rel="noopener noreferrer"
          className="flex items-center gap-2 rounded-md px-2 py-1.5 text-sm text-foreground-muted hover:bg-accent hover:text-foreground"
        >
          <Home className="size-4" />
          查看首页
        </a>
      </nav>
      <div className="mt-auto flex items-center gap-2 border-t pt-3">
        {user.avatar ? (
          <img src={user.avatar} alt="" className="size-7 rounded-full" />
        ) : (
          <span className="flex size-7 items-center justify-center rounded-full bg-secondary text-xs">
            {(user.nickname || user.username).slice(0, 1).toUpperCase()}
          </span>
        )}
        <span className="min-w-0 flex-1 truncate text-sm">
          {user.nickname || user.username}
        </span>
        <ThemeToggle />
        <Button
          variant="ghost"
          size="icon-sm"
          aria-label="退出登录"
          onClick={handleLogout}
        >
          <LogOut />
        </Button>
      </div>
    </div>
  )
}

function MobileBar({ user }: { user: SessionUser }) {
  const [open, setOpen] = useState(false)
  return (
    <header className="flex h-12 shrink-0 items-center gap-2 border-b bg-card px-3 md:hidden">
      <Sheet open={open} onOpenChange={setOpen}>
        <SheetTrigger asChild>
          <Button variant="ghost" size="icon-sm" aria-label="打开菜单">
            <Menu />
          </Button>
        </SheetTrigger>
        <SheetContent side="left" className="w-64 bg-background-subtle p-0">
          <SheetTitle className="sr-only">导航</SheetTitle>
          <SidebarBody user={user} onNavigate={() => setOpen(false)} />
        </SheetContent>
      </Sheet>
      <span className="text-sm font-semibold">Random API 管理后台</span>
    </header>
  )
}
