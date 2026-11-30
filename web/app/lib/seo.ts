import type { MetaDescriptor } from "react-router"

export const SITE_NAME = "Random API 随机API"
const SITE_DESCRIPTION =
  "免费稳定的随机图片 / 随机视频接口：二次元、风景、AI 图片等多个分类，<img> 或 CSS 背景直接引用即可，每次请求返回不同内容。"
const KEYWORDS =
  "随机图片API,随机图片接口,随机二次元图片,随机壁纸API,随机视频API,random image api"

/**
 * 站点地址: 构建期 (预渲染) 输出占位符, 由后端按 BASE_URL 注入; 浏览器端取当前域名。
 * 只用于 canonical / og:url 这类必须是绝对地址的字段
 */
function origin(): string {
  return typeof window === "undefined"
    ? "__SEO_ORIGIN__"
    : window.location.origin
}

/** 站点级标题 / 描述; 各路由的 meta 统一经这里拼接后缀 */
export function siteMeta(
  title?: string,
  description = SITE_DESCRIPTION
): MetaDescriptor[] {
  return [
    { title: title ? `${title} · ${SITE_NAME}` : SITE_NAME },
    { name: "description", content: description },
    { property: "og:site_name", content: SITE_NAME },
    { property: "og:title", content: title ?? SITE_NAME },
    { property: "og:description", content: description },
  ]
}

/** 首页: 在站点 meta 基础上补 canonical、og:url、关键词与 JSON-LD */
export function homeMeta(): MetaDescriptor[] {
  const base = origin()
  return [
    { title: `${SITE_NAME} · 随机图片与视频接口` },
    { name: "description", content: SITE_DESCRIPTION },
    { name: "keywords", content: KEYWORDS },
    { tagName: "link", rel: "canonical", href: `${base}/` },
    { property: "og:type", content: "website" },
    { property: "og:site_name", content: SITE_NAME },
    { property: "og:title", content: `${SITE_NAME} · 随机图片与视频接口` },
    { property: "og:description", content: SITE_DESCRIPTION },
    { property: "og:url", content: `${base}/` },
    { property: "og:locale", content: "zh_CN" },
    { name: "twitter:card", content: "summary" },
    {
      "script:ld+json": {
        "@context": "https://schema.org",
        "@type": "WebSite",
        name: SITE_NAME,
        url: `${base}/`,
        description: SITE_DESCRIPTION,
        inLanguage: "zh-CN",
      },
    },
  ]
}

/** 后台页面不进搜索引擎 */
export function adminMeta(title: string): MetaDescriptor[] {
  return [...siteMeta(title), { name: "robots", content: "noindex, nofollow" }]
}
