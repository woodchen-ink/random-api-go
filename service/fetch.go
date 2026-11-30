package service

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"random-api-go/database"
	"random-api-go/model"
)

// 数据源类型
const (
	TypeLankong  = "lankong"
	TypeManual   = "manual"
	TypeAPIGet   = "api_get"
	TypeAPIPost  = "api_post"
	TypeEndpoint = "endpoint"
	TypeS3       = "s3"
)

// ValidType 是否为支持的数据源类型
func ValidType(t string) bool {
	switch t {
	case TypeLankong, TypeManual, TypeAPIGet, TypeAPIPost, TypeEndpoint, TypeS3:
		return true
	}
	return false
}

// IsRealtime 实时类型每次请求都现取, 不进 URL 缓存
func IsRealtime(t string) bool {
	return t == TypeAPIGet || t == TypeAPIPost || t == TypeEndpoint
}

// needsPeriodicRefresh 上游内容会变、需要定期重新拉取的类型
func needsPeriodicRefresh(t string) bool {
	return t == TypeLankong || t == TypeS3
}

const lankongMaxRetriesKey = "lankong_max_retries"

// fetchList 拉取列表型数据源 (手动 / 兰空 / S3) 的全部 URL
func fetchList(kind, config string, rep *syncReporter) ([]string, error) {
	switch kind {
	case TypeManual:
		urls := parseManual(config)
		rep.page(1, 1, len(urls))
		return urls, nil
	case TypeLankong:
		var c model.LankongConfig
		if err := json.Unmarshal([]byte(config), &c); err != nil {
			return nil, fmt.Errorf("invalid lankong config: %w", err)
		}
		return NewLankongFetcherWithConfig(lankongMaxRetries()).FetchURLs(&c, rep)
	case TypeS3:
		var c model.S3Config
		if err := json.Unmarshal([]byte(config), &c); err != nil {
			return nil, fmt.Errorf("invalid s3 config: %w", err)
		}
		return NewS3Fetcher().FetchURLs(&c, rep)
	}
	return nil, fmt.Errorf("%s is realtime, not cacheable", kind)
}

// fetchAPI 实时请求接口型数据源; 请求方法以数据源类型为准
func fetchAPI(kind, config string) ([]string, error) {
	var c model.APIConfig
	if err := json.Unmarshal([]byte(config), &c); err != nil {
		return nil, fmt.Errorf("invalid api config: %w", err)
	}
	c.Method = "GET"
	if kind == TypeAPIPost {
		c.Method = "POST"
	}
	return NewAPIFetcher().FetchSingleURL(&c)
}

// parseManual 手动数据源: JSON `{"urls": [...]}` 或逐行文本 (# 开头为注释)
func parseManual(config string) []string {
	config = strings.TrimSpace(config)
	var m model.ManualConfig
	if err := json.Unmarshal([]byte(config), &m); err == nil {
		out := make([]string, 0, len(m.URLs))
		for _, u := range m.URLs {
			if u = strings.TrimSpace(u); u != "" {
				out = append(out, u)
			}
		}
		return out
	}
	var urls []string
	for _, line := range strings.Split(config, "\n") {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "#") {
			urls = append(urls, line)
		}
	}
	return urls
}

func lankongMaxRetries() int {
	if v, err := strconv.Atoi(strings.TrimSpace(database.GetConfig(lankongMaxRetriesKey, ""))); err == nil && v > 0 {
		return v
	}
	return 7
}
