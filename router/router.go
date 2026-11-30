// Package router 路由表: /api/* 为 JSON 接口, 其余路径交给随机端点 / 前端分流
package router

import (
	"net/http"

	"random-api-go/handler"
	"random-api-go/middleware"

	"github.com/woodchen-ink/go-web-utils/resputil"
)

// New 组装路由; web 为前端静态产物处理器, 为 nil 时只提供接口与随机端点
func New(h *handler.Handler, web http.Handler, limiter *middleware.RateLimiter) http.Handler {
	mux := http.NewServeMux()
	admin := h.RequireAdmin

	// 公开接口
	mux.HandleFunc("GET /api/home", h.Home)
	mux.HandleFunc("GET /api/health", h.Health)

	// 登录 (无需会话)
	mux.HandleFunc("GET /api/admin/oauth/login", h.OAuthLogin)
	mux.HandleFunc("GET /api/admin/oauth/callback", h.OAuthCallback)
	mux.HandleFunc("GET /api/admin/session", h.Session)

	// 管理端
	mux.HandleFunc("POST /api/admin/logout", admin(h.Logout))
	mux.HandleFunc("GET /api/admin/endpoints", admin(h.ListEndpoints))
	mux.HandleFunc("POST /api/admin/endpoints", admin(h.CreateEndpoint))
	mux.HandleFunc("PUT /api/admin/endpoints/sort-order", admin(h.ReorderEndpoints))
	mux.HandleFunc("PUT /api/admin/endpoints/{id}", admin(h.UpdateEndpoint))
	mux.HandleFunc("DELETE /api/admin/endpoints/{id}", admin(h.DeleteEndpoint))
	mux.HandleFunc("GET /api/admin/endpoints/{id}/data-sources", admin(h.ListSources))
	mux.HandleFunc("POST /api/admin/endpoints/{id}/data-sources", admin(h.CreateSource))
	mux.HandleFunc("GET /api/admin/data-sources/sync-progress", admin(h.SyncProgress))
	mux.HandleFunc("PUT /api/admin/data-sources/{id}", admin(h.UpdateSource))
	mux.HandleFunc("DELETE /api/admin/data-sources/{id}", admin(h.DeleteSource))
	mux.HandleFunc("POST /api/admin/data-sources/{id}/sync", admin(h.SyncSource))
	mux.HandleFunc("GET /api/admin/url-replace-rules", admin(h.ListRules))
	mux.HandleFunc("POST /api/admin/url-replace-rules", admin(h.CreateRule))
	mux.HandleFunc("PUT /api/admin/url-replace-rules/{id}", admin(h.UpdateRule))
	mux.HandleFunc("DELETE /api/admin/url-replace-rules/{id}", admin(h.DeleteRule))
	mux.HandleFunc("GET /api/admin/connections", admin(h.ListConnections))
	mux.HandleFunc("POST /api/admin/connections", admin(h.CreateConnection))
	mux.HandleFunc("POST /api/admin/connections/import", admin(h.ImportConnections))
	mux.HandleFunc("PUT /api/admin/connections/{id}", admin(h.UpdateConnection))
	mux.HandleFunc("DELETE /api/admin/connections/{id}", admin(h.DeleteConnection))
	mux.HandleFunc("GET /api/admin/home-config", admin(h.GetHomeConfig))
	mux.HandleFunc("PUT /api/admin/home-config", admin(h.PutHomeConfig))
	mux.HandleFunc("GET /api/admin/configs", admin(h.ListConfigs))
	mux.HandleFunc("PUT /api/admin/configs/{key}", admin(h.PutConfig))
	mux.HandleFunc("DELETE /api/admin/configs/{key}", admin(h.DeleteConfig))
	mux.HandleFunc("GET /api/admin/domain-stats", admin(h.DomainStats))
	mux.HandleFunc("GET /api/admin/domain-stats/paths", admin(h.DomainPaths))
	mux.HandleFunc("GET /api/admin/domain-stats/trend", admin(h.DomainTrend))
	mux.HandleFunc("PUT /api/admin/domain-stats/block", admin(h.SetDomainBlock))
	mux.HandleFunc("GET /api/admin/blocked-domains", admin(h.ListBlocked))

	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		resputil.FailStatus(w, http.StatusNotFound, handler.CodeNotFound, "api not found")
	})

	mux.HandleFunc("GET /robots.txt", h.Robots)
	mux.HandleFunc("GET /sitemap.xml", h.Sitemap)

	// 其余: 随机端点或前端页面
	mux.Handle("/", h.Dispatch(web, limiter))

	return middleware.Recovery(limiter.LimitAPI(mux))
}
