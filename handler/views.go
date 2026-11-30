package handler

import (
	"time"

	"random-api-go/model"
	"random-api-go/service"
)

func rfc3339(t time.Time) *string {
	if t.IsZero() {
		return nil
	}
	s := t.Format(time.RFC3339)
	return &s
}

func rfc3339Ptr(t *time.Time) *string {
	if t == nil {
		return nil
	}
	return rfc3339(*t)
}

// EndpointView 后台端点
type EndpointView struct {
	ID             uint         `json:"id"`
	Name           string       `json:"name"`
	URL            string       `json:"url"`
	Description    string       `json:"description"`
	IsActive       bool         `json:"isActive"`
	ShowOnHomepage bool         `json:"showOnHomepage"`
	SortOrder      int          `json:"sortOrder"`
	CreatedAt      *string      `json:"createdAt"`
	UpdatedAt      *string      `json:"updatedAt"`
	DataSources    []SourceView `json:"dataSources"`
	// TodayCalls / TotalCalls 今日 / 累计调用次数 (stats.json)
	TodayCalls int64 `json:"todayCalls"`
	TotalCalls int64 `json:"totalCalls"`
}

func (h *Handler) endpointView(e *model.APIEndpoint, sources []model.DataSource) EndpointView {
	today, total := h.svc.Calls.Calls(e.URL)
	views := make([]SourceView, 0, len(sources))
	for i := range sources {
		views = append(views, h.sourceView(&sources[i]))
	}
	return EndpointView{
		ID:             e.ID,
		Name:           e.Name,
		URL:            e.URL,
		Description:    e.Description,
		IsActive:       e.IsActive,
		ShowOnHomepage: e.ShowOnHomepage,
		SortOrder:      e.SortOrder,
		CreatedAt:      rfc3339(e.CreatedAt),
		UpdatedAt:      rfc3339(e.UpdatedAt),
		DataSources:    views,
		TodayCalls:     today,
		TotalCalls:     total,
	}
}

// SourceView 后台数据源; 引用对接配置时 config 不含连接字段 (含密钥)
type SourceView struct {
	ID           uint    `json:"id"`
	EndpointID   uint    `json:"endpointId"`
	Name         string  `json:"name"`
	Type         string  `json:"type"`
	Config       string  `json:"config"`
	ConnectionID *uint   `json:"connectionId"`
	IsActive     bool    `json:"isActive"`
	LastSync     *string `json:"lastSync"`
	CreatedAt    *string `json:"createdAt"`
	UpdatedAt    *string `json:"updatedAt"`
	// URLCount 内存中已缓存的 URL 数; 实时类型或尚未拉取时为 null
	URLCount *int `json:"urlCount"`
}

func (h *Handler) sourceView(s *model.DataSource) SourceView {
	cfg, connID := service.StripForView(s.Type, s.Config)
	return SourceView{
		ID:           s.ID,
		EndpointID:   s.EndpointID,
		Name:         s.Name,
		Type:         s.Type,
		Config:       cfg,
		ConnectionID: connID,
		IsActive:     s.IsActive,
		LastSync:     rfc3339Ptr(s.LastSync),
		CreatedAt:    rfc3339(s.CreatedAt),
		UpdatedAt:    rfc3339(s.UpdatedAt),
		URLCount:     h.svc.Cache.Len(s.ID),
	}
}

// SyncProgressView 数据源最近一次拉取的进度; running 为 false 时 urlCount / error 二选一给出结果
type SyncProgressView struct {
	SourceID   uint    `json:"sourceId"`
	Running    bool    `json:"running"`
	StartedAt  *string `json:"startedAt"`
	FinishedAt *string `json:"finishedAt"`
	// 兰空当前相册与序号 (从 1 开始); S3 / 手动为空
	Group      string `json:"group"`
	GroupIndex int    `json:"groupIndex"`
	GroupCount int    `json:"groupCount"`
	// 当前分组已完成页数与总页数; 总页数未知 (S3) 为 0
	Page      int     `json:"page"`
	PageCount int     `json:"pageCount"`
	Collected int     `json:"collected"`
	RetryAt   *string `json:"retryAt"`
	URLCount  *int    `json:"urlCount"`
	Error     string  `json:"error"`
}

func syncProgressView(p *service.SyncProgress) SyncProgressView {
	return SyncProgressView{
		SourceID:   p.SourceID,
		Running:    p.Running,
		StartedAt:  rfc3339(p.StartedAt),
		FinishedAt: rfc3339Ptr(p.FinishedAt),
		Group:      p.Group,
		GroupIndex: p.GroupIndex,
		GroupCount: p.GroupCount,
		Page:       p.Page,
		PageCount:  p.PageCount,
		Collected:  p.Collected,
		RetryAt:    rfc3339Ptr(p.RetryAt),
		URLCount:   p.URLCount,
		Error:      p.Error,
	}
}

// RuleView URL 替换规则; endpointName 为空表示全局规则
type RuleView struct {
	ID           uint    `json:"id"`
	EndpointID   *uint   `json:"endpointId"`
	EndpointName *string `json:"endpointName"`
	Name         string  `json:"name"`
	FromURL      string  `json:"fromUrl"`
	ToURL        string  `json:"toUrl"`
	IsActive     bool    `json:"isActive"`
	CreatedAt    *string `json:"createdAt"`
	UpdatedAt    *string `json:"updatedAt"`
}

func ruleView(r *service.RuleWithEndpoint) RuleView {
	endpointID := r.EndpointID
	if endpointID != nil && *endpointID == 0 {
		endpointID = nil
	}
	return RuleView{
		ID:           r.ID,
		EndpointID:   endpointID,
		EndpointName: r.EndpointName,
		Name:         r.Name,
		FromURL:      r.FromURL,
		ToURL:        r.ToURL,
		IsActive:     r.IsActive,
		CreatedAt:    rfc3339(r.CreatedAt),
		UpdatedAt:    rfc3339(r.UpdatedAt),
	}
}

// BlockedView 被禁用的来源域名
type BlockedView struct {
	ID        uint    `json:"id"`
	Domain    string  `json:"domain"`
	Reason    string  `json:"reason"`
	CreatedAt *string `json:"createdAt"`
}

// ConnectionView 对接配置; 密钥字段恒为空串, 编辑时留空即沿用原值
type ConnectionView struct {
	ID     uint                     `json:"id"`
	Name   string                   `json:"name"`
	Kind   string                   `json:"kind"`
	Config service.ConnectionConfig `json:"config"`
	// SecretHint 密钥末 4 位, 如 ••••a1b2; 未设置为 null
	SecretHint *string `json:"secretHint"`
	// UsedBy 引用它的数据源数; 大于 0 时不能删除
	UsedBy    int64   `json:"usedBy"`
	UpdatedAt *string `json:"updatedAt"`
}

func connectionView(c *service.ConnectionWithUsage) ConnectionView {
	cfg := service.ParsedConfig(&c.Row)
	var hint *string
	if secret := []rune(cfg.Secret(c.Row.Kind)); len(secret) > 0 {
		tail := secret
		if len(tail) > 4 {
			tail = tail[len(tail)-4:]
		}
		v := "••••" + string(tail)
		hint = &v
	}
	cfg.ClearSecrets()
	return ConnectionView{
		ID:         c.Row.ID,
		Name:       c.Row.Name,
		Kind:       c.Row.Kind,
		Config:     cfg,
		SecretHint: hint,
		UsedBy:     c.UsedBy,
		UpdatedAt:  rfc3339(c.Row.UpdatedAt),
	}
}
