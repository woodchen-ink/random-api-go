package handler

import (
	"bytes"
	"net/http"
)

// seoOriginPlaceholder 前端构建期写入的站点地址占位符
var seoOriginPlaceholder = []byte("__SEO_ORIGIN__")

// SEOInject 把 HTML 里的站点地址占位符替换为 BASE_URL; BASE_URL 启动时已校验不含需要转义的字符。
// 入参是共享缓存, bytes.ReplaceAll 总是返回新切片
func (h *Handler) SEOInject(_ *http.Request, html []byte) []byte {
	if !bytes.Contains(html, seoOriginPlaceholder) {
		return html
	}
	return bytes.ReplaceAll(html, seoOriginPlaceholder, []byte(h.svc.Cfg.BaseURL))
}

func writeText(w http.ResponseWriter, contentType, body string) {
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "public, max-age=3600")
	_, _ = w.Write([]byte(body))
}

// Robots GET /robots.txt
func (h *Handler) Robots(w http.ResponseWriter, r *http.Request) {
	base := h.svc.Cfg.BaseURL
	writeText(w, "text/plain; charset=utf-8",
		"User-agent: *\nAllow: /\nDisallow: /admin\nDisallow: /api/\n\nSitemap: "+base+"/sitemap.xml\n")
}

// Sitemap GET /sitemap.xml — 只有首页是可收录的公开页面
func (h *Handler) Sitemap(w http.ResponseWriter, r *http.Request) {
	base := h.svc.Cfg.BaseURL
	writeText(w, "application/xml; charset=utf-8", `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
  <url><loc>`+base+`/</loc><changefreq>daily</changefreq><priority>1.0</priority></url>
</urlset>
`)
}
