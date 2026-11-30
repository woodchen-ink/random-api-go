import { reactRouter } from "@react-router/dev/vite"
import tailwindcss from "@tailwindcss/vite"
import { defineConfig } from "vite"

// 本地开发: 接口与随机端点转发到 Rust 服务 (默认 5003)
const backend = process.env.BACKEND_URL ?? "http://localhost:5003"

export default defineConfig({
  resolve: { tsconfigPaths: true },
  plugins: [tailwindcss(), reactRouter()],
  server: {
    proxy: {
      "/api": { target: backend, changeOrigin: false },
    },
  },
})
