package service

import (
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Metrics 首页展示用的运行指标
type Metrics struct {
	startedAt time.Time

	mu         sync.Mutex
	latencyEMA float64
	hasLatency bool
}

// MetricsSnapshot 某一时刻的指标
type MetricsSnapshot struct {
	StartedAt        time.Time
	UptimeSeconds    int64
	NumCPU           int
	ActiveTasks      int
	AverageLatencyMs float64
	// MemoryBytes 常驻内存; 只在 Linux 上可读
	MemoryBytes *uint64
}

func NewMetrics() *Metrics {
	return &Metrics{startedAt: time.Now()}
}

// ObserveLatency 记录一次随机请求的解析耗时 (指数移动平均)
func (m *Metrics) ObserveLatency(ms float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.hasLatency {
		m.latencyEMA = m.latencyEMA*0.9 + ms*0.1
	} else {
		m.latencyEMA = ms
		m.hasLatency = true
	}
}

func (m *Metrics) Snapshot() MetricsSnapshot {
	m.mu.Lock()
	latency := m.latencyEMA
	m.mu.Unlock()
	return MetricsSnapshot{
		StartedAt:        m.startedAt,
		UptimeSeconds:    int64(time.Since(m.startedAt).Seconds()),
		NumCPU:           runtime.NumCPU(),
		ActiveTasks:      runtime.NumGoroutine(),
		AverageLatencyMs: latency,
		MemoryBytes:      residentMemory(),
	}
}

// residentMemory 读取 /proc/self/statm 第二列 (常驻页数) × 页大小
func residentMemory() *uint64 {
	raw, err := os.ReadFile("/proc/self/statm")
	if err != nil {
		return nil
	}
	fields := strings.Fields(string(raw))
	if len(fields) < 2 {
		return nil
	}
	pages, err := strconv.ParseUint(fields[1], 10, 64)
	if err != nil {
		return nil
	}
	v := pages * uint64(os.Getpagesize())
	return &v
}
