package service

import (
	"log"
	"path/filepath"

	"random-api-go/config"
	"random-api-go/stats"
)

// Services 业务服务集合, 启动时组装一次, 由 handler 共享
type Services struct {
	Cfg         *config.Config
	Catalog     *Catalog
	Cache       *URLCache
	Resolver    *Resolver
	DomainStats *DomainStatsService
	Calls       *stats.StatsManager
	Metrics     *Metrics
	Auth        *Auth
}

// New 组装服务并加载内存快照; URL 缓存从磁盘恢复, 未恢复的数据源由预加载器在后台拉取
func New(cfg *config.Config) (*Services, error) {
	catalog := NewCatalog()
	if err := catalog.Reload(); err != nil {
		return nil, err
	}
	cache := NewURLCache(filepath.Join(cfg.DataDir, "url-cache.json"))
	sources := catalog.Snapshot().AllListSources()
	restored := cache.Restore(sources)
	log.Printf("URL 缓存从磁盘恢复 %d/%d 个数据源", restored, len(sources))

	domainStats, err := NewDomainStatsService()
	if err != nil {
		return nil, err
	}
	return &Services{
		Cfg:         cfg,
		Catalog:     catalog,
		Cache:       cache,
		Resolver:    NewResolver(catalog, cache),
		DomainStats: domainStats,
		Calls:       stats.NewStatsManager(filepath.Join(cfg.DataDir, "stats.json")),
		Metrics:     NewMetrics(),
		Auth:        NewAuth(cfg),
	}, nil
}

// Shutdown 落盘内存中的统计
func (s *Services) Shutdown() {
	s.Calls.Shutdown()
	if err := s.DomainStats.Flush(); err != nil {
		log.Printf("域名统计落盘失败: %v", err)
	}
}
