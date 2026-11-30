// Package config 启动必需的环境变量配置; 其余配置存数据库 (configs 表)
package config

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Config 启动配置, 进程生命周期内只读
type Config struct {
	Port    string
	DataDir string
	WebDir  string
	// BaseURL 站点地址, 不带结尾斜杠; 用于 OAuth 回调与 SEO 注入
	BaseURL           string
	OAuthClientID     string
	OAuthClientSecret string
	// ServiceStartTime 原样透传给首页的服务起始时间 (ISO 8601), 为空时首页不显示总服务时长
	ServiceStartTime string
	// TrustedProxyHeader 可信代理写入真实 IP 的请求头; 为空时按常见转发头取 IP
	TrustedProxyHeader string
	TrustedProxyCIDRs  []string
}

var cfg Config

// Load 读取 .env (可选, 只补充缺失的环境变量) 与环境变量
func Load() error {
	loadEnvFile()

	cfg = Config{
		Port:               getEnv("PORT", ":5003"),
		DataDir:            getEnv("DATA_DIR", "./data"),
		WebDir:             getEnv("WEB_DIR", "./web/build/client"),
		BaseURL:            strings.TrimRight(getEnv("BASE_URL", "http://localhost:5003"), "/"),
		OAuthClientID:      getEnv("OAUTH_CLIENT_ID", ""),
		OAuthClientSecret:  getEnv("OAUTH_CLIENT_SECRET", ""),
		ServiceStartTime:   getEnv("SERVICE_START_TIME", ""),
		TrustedProxyHeader: getEnv("TRUSTED_PROXY_HEADER", ""),
	}
	if !strings.HasPrefix(cfg.BaseURL, "http://") && !strings.HasPrefix(cfg.BaseURL, "https://") {
		return fmt.Errorf("BASE_URL must start with http:// or https://")
	}
	// BASE_URL 会原样注入 HTML 属性与 JSON-LD, 不允许出现需要转义的字符
	if strings.ContainsAny(cfg.BaseURL, "\"'<>& ") {
		return fmt.Errorf("BASE_URL contains invalid characters")
	}
	if !strings.Contains(cfg.Port, ":") {
		cfg.Port = ":" + cfg.Port
	}
	if cfg.TrustedProxyHeader != "" {
		raw := getEnv("TRUSTED_PROXY_CIDRS", "10.0.0.0/8,172.16.0.0/12,192.168.0.0/16,127.0.0.1/32")
		for _, c := range strings.Split(raw, ",") {
			if c = strings.TrimSpace(c); c != "" {
				cfg.TrustedProxyCIDRs = append(cfg.TrustedProxyCIDRs, c)
			}
		}
	}
	return nil
}

// Get 返回已加载的配置
func Get() *Config {
	return &cfg
}

// SecureCookie 站点走 HTTPS 时 Cookie 带 Secure
func (c *Config) SecureCookie() bool {
	return strings.HasPrefix(c.BaseURL, "https://")
}

// OAuthConfigured CZL Connect 凭据是否齐全
func (c *Config) OAuthConfigured() bool {
	return c.OAuthClientID != "" && c.OAuthClientSecret != ""
}

// loadEnvFile 加载工作目录下的 .env, 只在环境变量缺失时生效
func loadEnvFile() {
	file, err := os.Open(".env")
	if err != nil {
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if len(value) >= 2 && (value[0] == '"' && value[len(value)-1] == '"' || value[0] == '\'' && value[len(value)-1] == '\'') {
			value = value[1 : len(value)-1]
		}
		if os.Getenv(key) == "" {
			_ = os.Setenv(key, value)
		}
	}
}

func getEnv(key, defaultValue string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return defaultValue
}
