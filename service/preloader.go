package service

import (
	"context"
	"log"
	"sync"
	"time"

	"random-api-go/database"
	"random-api-go/model"
)

const (
	preloadConcurrency = 5
	preloadInterval    = 30 * time.Minute
	refreshAfter       = 24 * time.Hour
)

// RunPreloader 启动后立即检查一次, 之后每 30 分钟检查: 未缓存的拉取, 兰空 / S3 超过 24 小时的重新拉取。
// 阻塞直到 ctx 取消, 调用方用 goroutine 启动
func RunPreloader(ctx context.Context, cache *URLCache) {
	ticker := time.NewTicker(preloadInterval)
	defer ticker.Stop()
	for {
		checkSources(ctx, cache)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func checkSources(ctx context.Context, cache *URLCache) {
	var rows []model.DataSource
	if err := database.DB.Where("is_active = ?", true).Find(&rows).Error; err != nil {
		log.Printf("预加载器读取数据源失败: %v", err)
		return
	}

	type job struct {
		ref    SourceRef
		cached bool
	}
	var due []job
	for _, r := range rows {
		if !ValidType(r.Type) || IsRealtime(r.Type) {
			continue
		}
		_, cached := cache.Get(r.ID)
		stale := needsPeriodicRefresh(r.Type) && (r.LastSync == nil || time.Since(*r.LastSync) > refreshAfter)
		if !cached || stale {
			due = append(due, job{ref: SourceRef{ID: r.ID, Type: r.Type, Config: r.Config}, cached: cached})
		}
	}
	if len(due) == 0 {
		return
	}
	log.Printf("正在刷新 %d 个数据源", len(due))

	sem := make(chan struct{}, preloadConcurrency)
	var wg sync.WaitGroup
	for _, j := range due {
		select {
		case <-ctx.Done():
			wg.Wait()
			return
		case sem <- struct{}{}:
		}
		wg.Add(1)
		go func(j job) {
			defer wg.Done()
			defer func() { <-sem }()
			// 已有缓存说明是到期刷新, 需要强制; 未缓存走普通加载即可 (同样会拉取)
			if _, err := cache.Load(j.ref, j.cached); err != nil {
				log.Printf("刷新数据源 %d 失败: %v", j.ref.ID, err)
			}
		}(j)
	}
	wg.Wait()
}
