// Package middleware 限流与通用 HTTP 中间件
package middleware

import (
	"log"
	"math"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/woodchen-ink/go-web-utils/iputil"
	"github.com/woodchen-ink/go-web-utils/resputil"
	"golang.org/x/time/rate"
)

// 每个 IP 每秒 20 次, 突发 40; 只用于随机端点与 /api, 不碰静态资源
const (
	perSecond = 20
	burst     = 40
	idleTTL   = 10 * time.Minute
)

// RateLimiter 按客户端 IP 的令牌桶
type RateLimiter struct {
	trusted *iputil.TrustedProxies

	mu       sync.Mutex
	limiters map[string]*entry
}

type entry struct {
	lim  *rate.Limiter
	seen time.Time
}

// NewRateLimiter header 非空时按可信代理取 IP; 否则按常见转发头取
func NewRateLimiter(header string, cidrs []string) *RateLimiter {
	rl := &RateLimiter{limiters: make(map[string]*entry)}
	if header != "" {
		tp, err := iputil.NewTrustedProxies(header, cidrs...)
		if err != nil {
			log.Printf("可信代理配置无效, 改按常见转发头取 IP: %v", err)
		} else {
			rl.trusted = tp
		}
	}
	go rl.cleanup()
	return rl
}

func (rl *RateLimiter) clientIP(r *http.Request) string {
	if rl.trusted != nil {
		return rl.trusted.ClientIP(r)
	}
	return iputil.GetClientIP(r)
}

// Allow 通过返回 true; 超限返回建议等待秒数
func (rl *RateLimiter) Allow(r *http.Request) (bool, int) {
	key := rl.clientIP(r)
	rl.mu.Lock()
	e, ok := rl.limiters[key]
	if !ok {
		e = &entry{lim: rate.NewLimiter(perSecond, burst)}
		rl.limiters[key] = e
	}
	e.seen = time.Now()
	rl.mu.Unlock()

	res := e.lim.Reserve()
	if d := res.Delay(); d > 0 {
		res.Cancel()
		return false, max(1, int(math.Ceil(d.Seconds())))
	}
	return true, 0
}

// cleanup 清理长时间未活动的 IP, 防止内存随访客数增长
func (rl *RateLimiter) cleanup() {
	for range time.Tick(time.Minute) {
		rl.mu.Lock()
		for k, e := range rl.limiters {
			if time.Since(e.seen) > idleTTL {
				delete(rl.limiters, k)
			}
		}
		rl.mu.Unlock()
	}
}

// LimitAPI /api 路由组的限流中间件
func (rl *RateLimiter) LimitAPI(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			if ok, retry := rl.Allow(r); !ok {
				w.Header().Set("Retry-After", strconv.Itoa(retry))
				resputil.FailStatus(w, http.StatusTooManyRequests, 42901, "too many requests")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// Recovery 捕获 panic, 返回 500
func Recovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				log.Printf("panic: %s %s: %v", r.Method, r.URL.Path, v)
				resputil.FailStatus(w, http.StatusInternalServerError, 50001, "internal error")
			}
		}()
		next.ServeHTTP(w, r)
	})
}
