import type { Config } from "@react-router/dev/config"

// 无运行时服务端: 构建期预渲染, 产物 build/client 由 Rust 服务托管
export default {
  ssr: false,
  prerender: ["/", "/admin", "/admin/rules", "/admin/connections", "/admin/home", "/admin/stats"],
} satisfies Config
