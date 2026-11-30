package service

import (
	"sync/atomic"

	"random-api-go/database"
	"random-api-go/model"
)

// Catalog 端点 / 数据源 / 替换规则的内存快照。
// 随机请求是热路径, 只读快照不查库; 管理端任何写操作后调用 Reload 整体重建 (几十个端点的量级, 重建足够快)
type Catalog struct {
	snap atomic.Pointer[Snapshot]
}

// Snapshot 某一时刻的只读视图
type Snapshot struct {
	// Ordered 按 sort_order 升序、创建时间倒序
	Ordered     []*EndpointEntry
	byURL       map[string]*EndpointEntry
	byID        map[uint]*EndpointEntry
	GlobalRules []Rule
}

// EndpointEntry 端点及其启用的数据源与专属规则
type EndpointEntry struct {
	ID             uint
	Name           string
	URL            string
	Description    string
	IsActive       bool
	ShowOnHomepage bool
	// Sources 只含启用且类型合法的数据源
	Sources []SourceRef
	// Rules 只含启用的、绑定本端点的规则
	Rules []Rule
}

// Rule URL 替换规则 (子串替换)
type Rule struct {
	From string
	To   string
}

func NewCatalog() *Catalog {
	c := &Catalog{}
	c.snap.Store(&Snapshot{byURL: map[string]*EndpointEntry{}, byID: map[uint]*EndpointEntry{}})
	return c
}

func (c *Catalog) Snapshot() *Snapshot {
	return c.snap.Load()
}

// ActiveByURL 按路径查启用的端点
func (s *Snapshot) ActiveByURL(url string) *EndpointEntry {
	if e := s.byURL[url]; e != nil && e.IsActive {
		return e
	}
	return nil
}

func (s *Snapshot) ByID(id uint) *EndpointEntry {
	return s.byID[id]
}

// Reload 从数据库重建快照
func (c *Catalog) Reload() error {
	var endpoints []model.APIEndpoint
	if err := database.DB.Order("sort_order ASC, created_at DESC").Find(&endpoints).Error; err != nil {
		return err
	}
	var sources []model.DataSource
	if err := database.DB.Where("is_active = ?", true).Order("id ASC").Find(&sources).Error; err != nil {
		return err
	}
	var rules []model.URLReplaceRule
	if err := database.DB.Where("is_active = ?", true).Order("id ASC").Find(&rules).Error; err != nil {
		return err
	}

	snap := &Snapshot{
		Ordered: make([]*EndpointEntry, 0, len(endpoints)),
		byURL:   make(map[string]*EndpointEntry, len(endpoints)),
		byID:    make(map[uint]*EndpointEntry, len(endpoints)),
	}
	for _, e := range endpoints {
		entry := &EndpointEntry{
			ID:             e.ID,
			Name:           e.Name,
			URL:            e.URL,
			Description:    e.Description,
			IsActive:       e.IsActive,
			ShowOnHomepage: e.ShowOnHomepage,
		}
		snap.Ordered = append(snap.Ordered, entry)
		snap.byURL[e.URL] = entry
		snap.byID[e.ID] = entry
	}
	for _, s := range sources {
		if e := snap.byID[s.EndpointID]; e != nil && ValidType(s.Type) {
			e.Sources = append(e.Sources, SourceRef{ID: s.ID, Type: s.Type, Config: s.Config})
		}
	}
	for _, r := range rules {
		rule := Rule{From: r.FromURL, To: r.ToURL}
		if r.FromURL == "" {
			continue
		}
		if r.EndpointID == nil || *r.EndpointID == 0 {
			snap.GlobalRules = append(snap.GlobalRules, rule)
		} else if e := snap.byID[*r.EndpointID]; e != nil {
			e.Rules = append(e.Rules, rule)
		}
	}
	c.snap.Store(snap)
	return nil
}

// AllListSources 所有启用端点下的列表型数据源, 用于启动恢复与预热
func (s *Snapshot) AllListSources() []SourceRef {
	var out []SourceRef
	for _, e := range s.Ordered {
		for _, src := range e.Sources {
			if !IsRealtime(src.Type) {
				out = append(out, src)
			}
		}
	}
	return out
}
