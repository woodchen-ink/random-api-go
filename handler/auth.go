package handler

import (
	"context"
	"log"
	"net/http"
	"strconv"
	"time"

	"random-api-go/service"

	"github.com/woodchen-ink/go-web-utils/cookieutil"
	"github.com/woodchen-ink/go-web-utils/resputil"
)

const (
	// SessionCookie 会话 Cookie 名
	SessionCookie = "ra_session"
	stateCookie   = "ra_oauth_state"
	stateTTL      = 10 * time.Minute
)

type ctxKey struct{}

func (h *Handler) cookieOpts(maxAge time.Duration) cookieutil.Options {
	// 回调是从 connect.czl.net 发起的顶层跳转, Lax 才能带上 state Cookie
	return cookieutil.Options{Secure: h.svc.Cfg.SecureCookie(), SameSite: http.SameSiteLaxMode, MaxAge: maxAge}
}

func cookieValue(r *http.Request, name string) string {
	if c, err := r.Cookie(name); err == nil {
		return c.Value
	}
	return ""
}

// redirect 站内跳转; 登录相关跳转一律不缓存
func redirect(w http.ResponseWriter, to string) {
	w.Header().Set("Location", to)
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusFound)
}

// RequireAdmin 校验会话 Cookie; 写操作额外做 CSRF double-submit 校验
func (h *Handler) RequireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := h.svc.Auth.Verify(cookieValue(r, SessionCookie))
		if user == nil {
			resputil.FailStatus(w, http.StatusUnauthorized, CodeUnauthorized, "login required")
			return
		}
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
		default:
			if !cookieutil.ValidateCSRF(r) {
				resputil.FailStatus(w, http.StatusForbidden, CodeCSRFFailed, "csrf token invalid")
				return
			}
		}
		next(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, user)))
	}
}

// OAuthLogin GET /api/admin/oauth/login — 生成 state 并跳转到 CZL Connect 授权页
func (h *Handler) OAuthLogin(w http.ResponseWriter, r *http.Request) {
	state, err := cookieutil.NewCSRFToken()
	if err != nil {
		redirect(w, "/admin?error=internal")
		return
	}
	url, err := h.svc.Auth.AuthorizeURL(state)
	if err != nil {
		log.Printf("OAuth 登录不可用: %v", err)
		redirect(w, "/admin?error=oauth_not_configured")
		return
	}
	cookieutil.SetAuth(w, stateCookie, state, h.cookieOpts(stateTTL))
	redirect(w, url)
}

// OAuthCallback GET /api/admin/oauth/callback — 校验 state, 换取用户信息, 下发会话与 CSRF Cookie
func (h *Handler) OAuthCallback(w http.ResponseWriter, r *http.Request) {
	cookieutil.Clear(w, stateCookie, h.cookieOpts(0))
	q := r.URL.Query()
	if e := q.Get("error"); e != "" {
		log.Printf("OAuth 授权被拒绝: %s", e)
		redirect(w, "/admin?error=oauth_denied")
		return
	}
	expected := cookieValue(r, stateCookie)
	code := q.Get("code")
	if expected == "" || q.Get("state") != expected || code == "" {
		log.Printf("OAuth 回调校验失败 (state 不匹配或缺少 code)")
		redirect(w, "/admin?error=oauth_state")
		return
	}
	user, err := h.svc.Auth.Login(code)
	if err != nil {
		log.Printf("OAuth 登录失败: %v", err)
		redirect(w, "/admin?error=oauth_failed")
		return
	}
	opts := h.cookieOpts(service.SessionTTL)
	csrf, err := cookieutil.NewCSRFToken()
	if err != nil {
		redirect(w, "/admin?error=internal")
		return
	}
	cookieutil.SetAuth(w, SessionCookie, h.svc.Auth.Issue(user), opts)
	cookieutil.SetCSRF(w, csrf, opts)
	log.Printf("管理员登录: id=%d username=%s", user.ID, user.Username)
	redirect(w, "/admin")
}

// Session GET /api/admin/session — 当前登录用户; 缺少 CSRF Cookie 时补发
func (h *Handler) Session(w http.ResponseWriter, r *http.Request) {
	user := h.svc.Auth.Verify(cookieValue(r, SessionCookie))
	if user == nil {
		resputil.FailStatus(w, http.StatusUnauthorized, CodeUnauthorized, "login required")
		return
	}
	if cookieValue(r, cookieutil.DefaultCSRFCookie) == "" {
		if csrf, err := cookieutil.NewCSRFToken(); err == nil {
			cookieutil.SetCSRF(w, csrf, h.cookieOpts(service.SessionTTL))
		}
	}
	ok(w, user)
}

// Logout POST /api/admin/logout
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	opts := h.cookieOpts(0)
	cookieutil.Clear(w, SessionCookie, opts)
	cookieutil.Clear(w, cookieutil.DefaultCSRFCookie, opts)
	ok(w, empty)
}

func itoa(n int) string { return strconv.Itoa(n) }
