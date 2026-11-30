import { useEffect, useState } from "react"
import { Monitor, Moon, Sun } from "lucide-react"
import { useTheme } from "next-themes"

import { Button } from "~/components/ui/button"

const ORDER = ["system", "light", "dark"] as const
const LABEL = { system: "跟随系统", light: "浅色", dark: "深色" }

/** 主题三档循环切换: 跟随系统 → 浅色 → 深色 */
export function ThemeToggle() {
  const { theme, setTheme } = useTheme()
  const [mounted, setMounted] = useState(false)
  useEffect(() => setMounted(true), [])

  const current = (mounted ? theme : "system") as (typeof ORDER)[number]
  const next = ORDER[(ORDER.indexOf(current) + 1) % ORDER.length]
  const Icon = current === "light" ? Sun : current === "dark" ? Moon : Monitor
  return (
    <Button
      variant="ghost"
      size="icon-sm"
      aria-label={`主题: ${LABEL[current]}`}
      title={`主题: ${LABEL[current]}`}
      onClick={() => setTheme(next)}
    >
      <Icon />
    </Button>
  )
}
