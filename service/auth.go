package service

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"random-api-go/config"
)

// CZL Connect OAuth2 登录与会话。
// 会话是服务端签名的无状态令牌 (HMAC-SHA256), 放在 HttpOnly Cookie 里; 签名密钥由 OAuth client secret 派生,
// 不需要额外的环境变量, 重启后会话仍有效, 更换 client secret 即让所有会话失效。令牌格式与 Rust 版一致, 两版切换不掉登录

const (
	authorizeURL = "https://connect.czl.net/oauth2/authorize"
	tokenURL     = "https://connect.czl.net/api/oauth2/token"
	userInfoURL  = "https://connect.czl.net/api/oauth2/userinfo"
	// SessionTTL 会话有效期
	SessionTTL = 7 * 24 * time.Hour
)

// ErrOAuthNotConfigured 缺少 OAUTH_CLIENT_ID / OAUTH_CLIENT_SECRET
var ErrOAuthNotConfigured = errors.New("oauth not configured")

// SessionUser 登录用户
type SessionUser struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
}

type sessionClaims struct {
	SessionUser
	Exp int64 `json:"exp"`
}

// Auth 登录与会话签发
type Auth struct {
	cfg  *config.Config
	http *http.Client
	key  []byte
}

func NewAuth(cfg *config.Config) *Auth {
	sum := sha256.Sum256([]byte("random-api-session-v1:" + cfg.OAuthClientSecret))
	return &Auth{cfg: cfg, http: &http.Client{Timeout: 10 * time.Second}, key: sum[:]}
}

// RedirectURI CZL Connect 上登记的回调地址
func (a *Auth) RedirectURI() string {
	return a.cfg.BaseURL + "/api/admin/oauth/callback"
}

// AuthorizeURL 授权页地址
func (a *Auth) AuthorizeURL(state string) (string, error) {
	if !a.cfg.OAuthConfigured() {
		return "", ErrOAuthNotConfigured
	}
	q := url.Values{}
	q.Set("client_id", a.cfg.OAuthClientID)
	q.Set("redirect_uri", a.RedirectURI())
	q.Set("response_type", "code")
	q.Set("scope", "read write")
	q.Set("state", state)
	return authorizeURL + "?" + q.Encode(), nil
}

// Login 授权码换取用户信息
func (a *Auth) Login(code string) (*SessionUser, error) {
	if !a.cfg.OAuthConfigured() {
		return nil, ErrOAuthNotConfigured
	}
	token, err := a.exchange(code)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest(http.MethodGet, userInfoURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := a.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("userinfo: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("userinfo: status %d", resp.StatusCode)
	}
	var user SessionUser
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return nil, fmt.Errorf("userinfo: %w", err)
	}
	return &user, nil
}

// exchange 先用 Basic Auth 认证客户端, 失败再把凭据放进表单
func (a *Auth) exchange(code string) (string, error) {
	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("code", code)
	form.Set("redirect_uri", a.RedirectURI())

	req, err := http.NewRequest(http.MethodPost, tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetBasicAuth(a.cfg.OAuthClientID, a.cfg.OAuthClientSecret)
	token, firstErr := a.postToken(req)
	if firstErr == nil {
		return token, nil
	}
	log.Printf("OAuth Basic Auth 换取令牌失败, 改用表单凭据重试: %v", firstErr)

	form.Set("client_id", a.cfg.OAuthClientID)
	form.Set("client_secret", a.cfg.OAuthClientSecret)
	req, err = http.NewRequest(http.MethodPost, tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return a.postToken(req)
}

func (a *Auth) postToken(req *http.Request) (string, error) {
	resp, err := a.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("token exchange: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if resp.StatusCode != http.StatusOK {
		snippet := string(body)
		if len(snippet) > 200 {
			snippet = snippet[:200]
		}
		return "", fmt.Errorf("token exchange: status %d: %s", resp.StatusCode, snippet)
	}
	var t struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(body, &t); err != nil || t.AccessToken == "" {
		return "", errors.New("token exchange: empty access_token")
	}
	return t.AccessToken, nil
}

// Issue 签发会话令牌
func (a *Auth) Issue(u *SessionUser) string {
	claims, _ := json.Marshal(sessionClaims{SessionUser: *u, Exp: time.Now().Add(SessionTTL).Unix()})
	payload := base64.RawURLEncoding.EncodeToString(claims)
	return payload + "." + base64.RawURLEncoding.EncodeToString(a.sign(payload))
}

// Verify 校验会话令牌, 无效或过期返回 nil
func (a *Auth) Verify(token string) *SessionUser {
	payload, sig, ok := strings.Cut(token, ".")
	if !ok {
		return nil
	}
	got, err := base64.RawURLEncoding.DecodeString(sig)
	if err != nil || !hmac.Equal(got, a.sign(payload)) {
		return nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(payload)
	if err != nil {
		return nil
	}
	var c sessionClaims
	if json.Unmarshal(raw, &c) != nil || c.Exp <= time.Now().Unix() {
		return nil
	}
	return &c.SessionUser
}

func (a *Auth) sign(payload string) []byte {
	mac := hmac.New(sha256.New, a.key)
	mac.Write([]byte(payload))
	return mac.Sum(nil)
}
