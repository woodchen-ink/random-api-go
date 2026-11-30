package service

import (
	"sync"
	"time"
)

// SyncProgress 列表型数据源一次拉取的进度; 每个数据源只保留最近一次, 仅存内存
type SyncProgress struct {
	SourceID   uint
	Running    bool
	StartedAt  time.Time
	FinishedAt *time.Time
	// 兰空按相册分组: 当前相册 ID 与序号 (从 1 开始); S3 不分组
	Group      string
	GroupIndex int
	GroupCount int
	// 当前分组已拉取页数与总页数; 总页数未知 (S3) 时为 0
	Page      int
	PageCount int
	Collected int
	// 遇到失败等待重试时的下次重试时间
	RetryAt *time.Time
	// 结束后的结果: 成功为 URL 数, 失败为英文错误
	URLCount *int
	Error    string
}

// syncTracker 各数据源最近一次拉取的进度
type syncTracker struct {
	mu    sync.Mutex
	items map[uint]*SyncProgress
}

func newSyncTracker() *syncTracker {
	return &syncTracker{items: make(map[uint]*SyncProgress)}
}

func (t *syncTracker) start(id uint) *syncReporter {
	p := &SyncProgress{SourceID: id, Running: true, StartedAt: time.Now()}
	t.mu.Lock()
	t.items[id] = p
	t.mu.Unlock()
	return &syncReporter{t: t, p: p}
}

func (t *syncTracker) running(id uint) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	p, ok := t.items[id]
	return ok && p.Running
}

func (t *syncTracker) forget(id uint) {
	t.mu.Lock()
	delete(t.items, id)
	t.mu.Unlock()
}

func (t *syncTracker) snapshot() []SyncProgress {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := make([]SyncProgress, 0, len(t.items))
	for _, p := range t.items {
		out = append(out, *p)
	}
	return out
}

// syncReporter 拉取过程中上报进度; nil 时所有方法为空操作 (不需要进度的调用方传 nil)
type syncReporter struct {
	t *syncTracker
	p *SyncProgress
}

func (r *syncReporter) update(f func(p *SyncProgress)) {
	if r == nil {
		return
	}
	r.t.mu.Lock()
	f(r.p)
	r.t.mu.Unlock()
}

// group 开始拉取第 index 个分组 (从 1 开始)
func (r *syncReporter) group(name string, index, count int) {
	r.update(func(p *SyncProgress) {
		p.Group, p.GroupIndex, p.GroupCount = name, index, count
		p.Page, p.PageCount = 0, 0
	})
}

// page 当前分组完成第 page 页, 本页新增 added 个 URL
func (r *syncReporter) page(page, pageCount, added int) {
	r.update(func(p *SyncProgress) {
		p.Page, p.PageCount = page, pageCount
		p.Collected += added
		p.RetryAt = nil
	})
}

func (r *syncReporter) retry(at time.Time) {
	r.update(func(p *SyncProgress) { p.RetryAt = &at })
}

func (r *syncReporter) finish(urlCount int, err error) {
	r.update(func(p *SyncProgress) {
		now := time.Now()
		p.Running, p.FinishedAt, p.RetryAt = false, &now, nil
		switch {
		case err != nil:
			p.Error = err.Error()
		case urlCount == 0:
			p.Error = errNoURL
		default:
			p.URLCount = &urlCount
		}
	})
}

const errNoURL = "data source returned no url"
