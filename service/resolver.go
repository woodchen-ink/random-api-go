package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math/rand/v2"
	"strings"

	"random-api-go/model"
)

const maxEndpointDepth = 5

// ErrEndpointNotFound 路径不是启用的端点
var ErrEndpointNotFound = errors.New("endpoint not found")

// Resolver 把端点路径解析为一个随机 URL
type Resolver struct {
	catalog *Catalog
	cache   *URLCache
}

func NewResolver(catalog *Catalog, cache *URLCache) *Resolver {
	return &Resolver{catalog: catalog, cache: cache}
}

// Resolve 端点不存在返回 ErrEndpointNotFound; 所有数据源都失败返回其它错误
func (r *Resolver) Resolve(path string) (string, error) {
	snap := r.catalog.Snapshot()
	entry := snap.ActiveByURL(path)
	if entry == nil {
		return "", ErrEndpointNotFound
	}
	return r.resolveEntry(snap, entry, 0)
}

// resolveEntry 数据源随机排序后依次尝试: 已就绪的 (实时类型或已缓存) 优先,
// 有就绪数据源时未缓存的只在后台预热, 不拖慢本次请求
func (r *Resolver) resolveEntry(snap *Snapshot, entry *EndpointEntry, depth int) (string, error) {
	if len(entry.Sources) == 0 {
		return "", fmt.Errorf("endpoint %d has no active source", entry.ID)
	}
	order := make([]SourceRef, len(entry.Sources))
	copy(order, entry.Sources)
	rand.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })

	var ready, cold []SourceRef
	for _, s := range order {
		if _, ok := r.cache.Get(s.ID); ok || IsRealtime(s.Type) {
			ready = append(ready, s)
		} else {
			cold = append(cold, s)
		}
	}
	if len(ready) > 0 {
		for _, s := range cold {
			r.cache.Warm(s)
		}
	}

	var lastErr error
	for _, s := range append(ready, cold...) {
		url, err := r.resolveSource(snap, s, depth)
		if err == nil {
			return applyRules(url, entry.Rules, snap.GlobalRules), nil
		}
		log.Printf("端点 %d 的数据源 %d 失败, 尝试下一个: %v", entry.ID, s.ID, err)
		lastErr = err
	}
	return "", fmt.Errorf("endpoint %d all sources failed, last: %w", entry.ID, lastErr)
}

func (r *Resolver) resolveSource(snap *Snapshot, s SourceRef, depth int) (string, error) {
	switch s.Type {
	case TypeEndpoint:
		if depth >= maxEndpointDepth {
			return "", errors.New("endpoint nesting too deep")
		}
		var c model.EndpointConfig
		if err := json.Unmarshal([]byte(s.Config), &c); err != nil {
			return "", fmt.Errorf("invalid endpoint config: %w", err)
		}
		if len(c.EndpointIDs) == 0 {
			return "", errors.New("no endpoint ids")
		}
		targetID := c.EndpointIDs[rand.IntN(len(c.EndpointIDs))]
		target := snap.ByID(targetID)
		if target == nil || !target.IsActive {
			return "", fmt.Errorf("referenced endpoint %d missing or inactive", targetID)
		}
		return r.resolveEntry(snap, target, depth+1)
	case TypeAPIGet, TypeAPIPost:
		urls, err := fetchAPI(s.Type, s.Config)
		if err != nil {
			return "", err
		}
		return pick(urls)
	default:
		urls, err := r.cache.Load(s, false)
		if err != nil {
			return "", err
		}
		return pick(urls)
	}
}

func pick(urls []string) (string, error) {
	if len(urls) == 0 {
		return "", errors.New("source is empty")
	}
	return urls[rand.IntN(len(urls))], nil
}

// applyRules 先应用端点专属规则, 再应用全局规则
func applyRules(url string, own, global []Rule) string {
	for _, rules := range [][]Rule{own, global} {
		for _, rule := range rules {
			url = strings.ReplaceAll(url, rule.From, rule.To)
		}
	}
	return url
}
