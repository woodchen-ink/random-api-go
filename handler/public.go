package handler

import (
	"math"
	"net/http"
	"time"

	"random-api-go/database"
	"random-api-go/service"
)

type homeSystem struct {
	StartedAt        string  `json:"startedAt"`
	UptimeSeconds    int64   `json:"uptimeSeconds"`
	NumCPU           int     `json:"numCpu"`
	ActiveTasks      int     `json:"activeTasks"`
	AverageLatencyMs float64 `json:"averageLatencyMs"`
	MemoryBytes      *uint64 `json:"memoryBytes"`
}

type homeEndpoint struct {
	Name        string `json:"name"`
	URL         string `json:"url"`
	Description string `json:"description"`
	TodayCalls  int64  `json:"todayCalls"`
	TotalCalls  int64  `json:"totalCalls"`
	// TotalURLs 可随机的 URL 数: 列表型取缓存数量, 实时类型 (接口 / 引用端点) 每个计 1
	TotalURLs int `json:"totalUrls"`
}

type homeView struct {
	Content          string         `json:"content"`
	ServiceStartTime *string        `json:"serviceStartTime"`
	TodayCallsTotal  int64          `json:"todayCallsTotal"`
	System           homeSystem     `json:"system"`
	Endpoints        []homeEndpoint `json:"endpoints"`
}

// Home GET /api/home — 首页一次性取全: 正文、运行指标、首页可见端点及其统计
func (h *Handler) Home(w http.ResponseWriter, r *http.Request) {
	s := h.svc
	content := database.GetConfig(homepageContentKey, "")
	if content == "" {
		content = defaultHomepage
	}
	endpoints := make([]homeEndpoint, 0)
	var todayTotal int64
	for _, e := range s.Catalog.Snapshot().Ordered {
		if !e.IsActive || !e.ShowOnHomepage {
			continue
		}
		today, total := s.Calls.Calls(e.URL)
		urls := 0
		for _, src := range e.Sources {
			if service.IsRealtime(src.Type) {
				urls++
			} else if n := s.Cache.Len(src.ID); n != nil {
				urls += *n
			}
		}
		todayTotal += today
		endpoints = append(endpoints, homeEndpoint{
			Name: e.Name, URL: e.URL, Description: e.Description,
			TodayCalls: today, TotalCalls: total, TotalURLs: urls,
		})
	}
	var startTime *string
	if s.Cfg.ServiceStartTime != "" {
		startTime = &s.Cfg.ServiceStartTime
	}
	m := s.Metrics.Snapshot()
	ok(w, homeView{
		Content:          content,
		ServiceStartTime: startTime,
		TodayCallsTotal:  todayTotal,
		System: homeSystem{
			StartedAt:        m.StartedAt.Format(time.RFC3339),
			UptimeSeconds:    m.UptimeSeconds,
			NumCPU:           m.NumCPU,
			ActiveTasks:      m.ActiveTasks,
			AverageLatencyMs: math.Round(m.AverageLatencyMs*100) / 100,
			MemoryBytes:      m.MemoryBytes,
		},
		Endpoints: endpoints,
	})
}

// Health GET /api/health
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	snap := h.svc.Catalog.Snapshot()
	active := 0
	for _, e := range snap.Ordered {
		if e.IsActive {
			active++
		}
	}
	sources, urls := h.svc.Cache.Stats()
	ok(w, map[string]any{
		"status":          "healthy",
		"timestamp":       time.Now().Unix(),
		"endpointsTotal":  len(snap.Ordered),
		"endpointsActive": active,
		"cachedSources":   sources,
		"cachedUrls":      urls,
	})
}
