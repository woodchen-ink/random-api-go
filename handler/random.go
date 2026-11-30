package handler

import (
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"random-api-go/service"

	"github.com/woodchen-ink/go-web-utils/uautil"
)

// 随机端点与前端页面的分流。
// 未被 /api 等路由命中的请求进入 Dispatch: 路径正好是启用的端点 → 随机跳转; 否则交给前端静态产物。
// 随机端点依次经过: 仅限浏览器 → Referer 黑名单 → 按 IP 限流 → 记录来源统计 → 解析并 302。
// 响应是纯文本 / 跳转 (被 <img> 等直接引用), 不走 JSON 包装

const resolveTimeout = 10 * time.Second

// RateChecker 按客户端限流; 超限返回建议等待秒数
type RateChecker interface {
	Allow(r *http.Request) (bool, int)
}

// Dispatch 兜底路由
func (h *Handler) Dispatch(web http.Handler, limiter RateChecker) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/")
		if path != "" && h.svc.Catalog.Snapshot().ActiveByURL(path) != nil {
			h.serveRandom(w, r, path, limiter)
			return
		}
		if web == nil {
			plain(w, http.StatusNotFound, "404 page not found")
			return
		}
		web.ServeHTTP(w, r)
	})
}

func (h *Handler) serveRandom(w http.ResponseWriter, r *http.Request, path string, limiter RateChecker) {
	if !uautil.IsBrowser(r) {
		plain(w, http.StatusForbidden, "Browser access only")
		return
	}
	s := h.svc
	domain := service.ExtractDomain(r.Referer())
	if s.DomainStats.IsBlocked(domain) {
		plain(w, http.StatusForbidden, "Referer host has been blocked")
		return
	}
	if allowed, retry := limiter.Allow(r); !allowed {
		w.Header().Set("Retry-After", itoa(retry))
		plain(w, http.StatusTooManyRequests, "Too many requests")
		return
	}
	s.DomainStats.Record(domain, "/"+path)

	started := time.Now()
	type result struct {
		url string
		err error
	}
	done := make(chan result, 1)
	go func() {
		u, err := s.Resolver.Resolve(path)
		done <- result{u, err}
	}()

	var res result
	select {
	case res = <-done:
	case <-time.After(resolveTimeout):
		log.Printf("随机端点 /%s 解析超时", path)
		plain(w, http.StatusGatewayTimeout, "request timeout")
		return
	}
	s.Metrics.ObserveLatency(float64(time.Since(started).Microseconds()) / 1000)

	switch {
	case res.err == nil:
		s.Calls.IncrementCalls(path)
		w.Header().Set("Location", res.url)
		// 每次都应得到新的随机结果, 禁止浏览器与 CDN 缓存跳转
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusFound)
	case errors.Is(res.err, service.ErrEndpointNotFound):
		plain(w, http.StatusNotFound, "endpoint not found")
	default:
		log.Printf("随机端点 /%s 不可用: %v", path, res.err)
		plain(w, http.StatusServiceUnavailable, "no url available, please retry later")
	}
}

func plain(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(msg + "\n"))
}
