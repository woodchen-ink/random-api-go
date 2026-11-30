package handler

import (
	"net/http"
	"strconv"
	"strings"

	"random-api-go/database"
	"random-api-go/model"
	"random-api-go/service"

	"github.com/woodchen-ink/go-web-utils/resputil"
)

// ---- 端点与数据源 ----

func (h *Handler) ListEndpoints(w http.ResponseWriter, r *http.Request) {
	rows, err := h.svc.ListEndpoints()
	if err != nil {
		fail(w, r, err)
		return
	}
	out := make([]EndpointView, 0, len(rows))
	for i := range rows {
		out = append(out, h.endpointView(&rows[i].Endpoint, rows[i].Sources))
	}
	ok(w, out)
}

func (h *Handler) CreateEndpoint(w http.ResponseWriter, r *http.Request) {
	var in service.EndpointInput
	if !decode(w, r, &in) {
		return
	}
	e, err := h.svc.CreateEndpoint(in)
	if err != nil {
		fail(w, r, err)
		return
	}
	ok(w, h.endpointView(e, nil))
}

func (h *Handler) UpdateEndpoint(w http.ResponseWriter, r *http.Request) {
	id, okID := pathID(w, r)
	if !okID {
		return
	}
	var in service.EndpointInput
	if !decode(w, r, &in) {
		return
	}
	e, err := h.svc.UpdateEndpoint(id, in)
	if err != nil {
		fail(w, r, err)
		return
	}
	sources, err := h.svc.ListSources(id)
	if err != nil {
		fail(w, r, err)
		return
	}
	ok(w, h.endpointView(e, sources))
}

func (h *Handler) DeleteEndpoint(w http.ResponseWriter, r *http.Request) {
	id, okID := pathID(w, r)
	if !okID {
		return
	}
	if err := h.svc.DeleteEndpoint(id); err != nil {
		fail(w, r, err)
		return
	}
	ok(w, empty)
}

func (h *Handler) ReorderEndpoints(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Items []service.SortItem `json:"items"`
	}
	if !decode(w, r, &in) {
		return
	}
	if err := h.svc.ReorderEndpoints(in.Items); err != nil {
		fail(w, r, err)
		return
	}
	ok(w, empty)
}

func (h *Handler) ListSources(w http.ResponseWriter, r *http.Request) {
	id, okID := pathID(w, r)
	if !okID {
		return
	}
	rows, err := h.svc.ListSources(id)
	if err != nil {
		fail(w, r, err)
		return
	}
	out := make([]SourceView, 0, len(rows))
	for i := range rows {
		out = append(out, h.sourceView(&rows[i]))
	}
	ok(w, out)
}

func (h *Handler) CreateSource(w http.ResponseWriter, r *http.Request) {
	id, okID := pathID(w, r)
	if !okID {
		return
	}
	var in service.SourceInput
	if !decode(w, r, &in) {
		return
	}
	row, err := h.svc.CreateSource(id, in)
	if err != nil {
		fail(w, r, err)
		return
	}
	ok(w, h.sourceView(row))
}

func (h *Handler) UpdateSource(w http.ResponseWriter, r *http.Request) {
	id, okID := pathID(w, r)
	if !okID {
		return
	}
	var in service.SourceInput
	if !decode(w, r, &in) {
		return
	}
	row, err := h.svc.UpdateSource(id, in)
	if err != nil {
		fail(w, r, err)
		return
	}
	ok(w, h.sourceView(row))
}

func (h *Handler) DeleteSource(w http.ResponseWriter, r *http.Request) {
	id, okID := pathID(w, r)
	if !okID {
		return
	}
	if err := h.svc.DeleteSource(id); err != nil {
		fail(w, r, err)
		return
	}
	ok(w, empty)
}

func (h *Handler) SyncSource(w http.ResponseWriter, r *http.Request) {
	id, okID := pathID(w, r)
	if !okID {
		return
	}
	row, err := h.svc.SyncSource(id)
	if err != nil {
		fail(w, r, err)
		return
	}
	ok(w, h.sourceView(row))
}

// SyncProgress 各列表型数据源最近一次拉取的进度, 前端轮询
func (h *Handler) SyncProgress(w http.ResponseWriter, r *http.Request) {
	items := h.svc.Cache.Progress()
	out := make([]SyncProgressView, 0, len(items))
	for i := range items {
		out = append(out, syncProgressView(&items[i]))
	}
	ok(w, out)
}

// ---- URL 替换规则 ----

func (h *Handler) ListRules(w http.ResponseWriter, r *http.Request) {
	rows, err := h.svc.ListRules()
	if err != nil {
		fail(w, r, err)
		return
	}
	out := make([]RuleView, 0, len(rows))
	for i := range rows {
		out = append(out, ruleView(&rows[i]))
	}
	ok(w, out)
}

func (h *Handler) CreateRule(w http.ResponseWriter, r *http.Request) {
	var in service.RuleInput
	if !decode(w, r, &in) {
		return
	}
	row, err := h.svc.CreateRule(in)
	if err != nil {
		fail(w, r, err)
		return
	}
	ok(w, ruleView(row))
}

func (h *Handler) UpdateRule(w http.ResponseWriter, r *http.Request) {
	id, okID := pathID(w, r)
	if !okID {
		return
	}
	var in service.RuleInput
	if !decode(w, r, &in) {
		return
	}
	row, err := h.svc.UpdateRule(id, in)
	if err != nil {
		fail(w, r, err)
		return
	}
	ok(w, ruleView(row))
}

func (h *Handler) DeleteRule(w http.ResponseWriter, r *http.Request) {
	id, okID := pathID(w, r)
	if !okID {
		return
	}
	if err := h.svc.DeleteRule(id); err != nil {
		fail(w, r, err)
		return
	}
	ok(w, empty)
}

// ---- 对接配置 ----

func (h *Handler) ListConnections(w http.ResponseWriter, r *http.Request) {
	rows, err := h.svc.ListConnections()
	if err != nil {
		fail(w, r, err)
		return
	}
	out := make([]ConnectionView, 0, len(rows))
	for i := range rows {
		out = append(out, connectionView(&rows[i]))
	}
	ok(w, out)
}

func (h *Handler) CreateConnection(w http.ResponseWriter, r *http.Request) {
	var in service.ConnectionInput
	if !decode(w, r, &in) {
		return
	}
	c, err := h.svc.CreateConnection(in)
	if err != nil {
		fail(w, r, err)
		return
	}
	ok(w, connectionView(c))
}

func (h *Handler) UpdateConnection(w http.ResponseWriter, r *http.Request) {
	id, okID := pathID(w, r)
	if !okID {
		return
	}
	var in service.ConnectionInput
	if !decode(w, r, &in) {
		return
	}
	c, err := h.svc.UpdateConnection(id, in)
	if err != nil {
		fail(w, r, err)
		return
	}
	ok(w, connectionView(c))
}

func (h *Handler) DeleteConnection(w http.ResponseWriter, r *http.Request) {
	id, okID := pathID(w, r)
	if !okID {
		return
	}
	if err := h.svc.DeleteConnection(id); err != nil {
		fail(w, r, err)
		return
	}
	ok(w, empty)
}

func (h *Handler) ImportConnections(w http.ResponseWriter, r *http.Request) {
	res, err := h.svc.ImportConnections()
	if err != nil {
		fail(w, r, err)
		return
	}
	ok(w, res)
}

// ---- 首页内容与通用配置 ----

const (
	homepageContentKey = "homepage_content"
	defaultHomepage    = "# 欢迎使用随机API服务\n\n这是一个可配置的随机API服务。"
)

// protectedKeys 不能在通用配置里删除的键
var protectedKeys = map[string]bool{homepageContentKey: true}

type homeContent struct {
	Content string `json:"content"`
}

func (h *Handler) GetHomeConfig(w http.ResponseWriter, r *http.Request) {
	ok(w, homeContent{Content: database.GetConfig(homepageContentKey, "")})
}

func (h *Handler) PutHomeConfig(w http.ResponseWriter, r *http.Request) {
	var in homeContent
	if !decode(w, r, &in) {
		return
	}
	if err := database.SetConfig(homepageContentKey, in.Content, "string"); err != nil {
		fail(w, r, err)
		return
	}
	ok(w, in)
}

type configView struct {
	Key       string  `json:"key"`
	Value     string  `json:"value"`
	Type      string  `json:"type"`
	UpdatedAt *string `json:"updatedAt"`
	Deletable bool    `json:"deletable"`
}

func (h *Handler) ListConfigs(w http.ResponseWriter, r *http.Request) {
	rows, err := database.ListConfigs()
	if err != nil {
		fail(w, r, err)
		return
	}
	out := make([]configView, 0, len(rows))
	for _, c := range rows {
		t := c.Type
		if t == "" {
			t = "string"
		}
		out = append(out, configView{Key: c.Key, Value: c.Value, Type: t, UpdatedAt: rfc3339(c.UpdatedAt), Deletable: !protectedKeys[c.Key]})
	}
	ok(w, out)
}

func (h *Handler) PutConfig(w http.ResponseWriter, r *http.Request) {
	key := strings.TrimSpace(r.PathValue("key"))
	if key == "" || len(key) > 100 {
		resputil.FailStatus(w, http.StatusBadRequest, CodeInvalidRequest, "invalid config key")
		return
	}
	var in struct {
		Value string `json:"value"`
		Type  string `json:"type"`
	}
	if !decode(w, r, &in) {
		return
	}
	switch in.Type {
	case "":
		in.Type = "string"
	case "string", "number", "boolean", "json":
	default:
		resputil.FailStatus(w, http.StatusBadRequest, CodeInvalidRequest, "invalid config type")
		return
	}
	if err := database.SetConfig(key, in.Value, in.Type); err != nil {
		fail(w, r, err)
		return
	}
	ok(w, empty)
}

func (h *Handler) DeleteConfig(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	if protectedKeys[key] {
		resputil.FailStatus(w, http.StatusBadRequest, CodeInvalidRequest, "config key is protected")
		return
	}
	found, err := database.DeleteConfig(key)
	if err != nil {
		fail(w, r, err)
		return
	}
	if !found {
		resputil.FailStatus(w, http.StatusNotFound, CodeNotFound, "config not found")
		return
	}
	ok(w, empty)
}

// ---- 来源域名统计 ----

func (h *Handler) DomainStats(w http.ResponseWriter, r *http.Request) {
	d := h.svc.DomainStats
	summary, err := d.Summary()
	if err != nil {
		fail(w, r, err)
		return
	}
	out := map[string]any{"summary": summary}
	for key, rg := range map[string]service.StatsRange{
		"top24Hours": service.RangeDay, "top7Days": service.RangeWeek,
		"top30Days": service.RangeMonth, "topTotal": service.RangeTotal,
	} {
		list, err := d.TopDomains(rg)
		if err != nil {
			fail(w, r, err)
			return
		}
		out[key] = list
	}
	ok(w, out)
}

func (h *Handler) DomainPaths(w http.ResponseWriter, r *http.Request) {
	domain := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("domain")))
	if domain == "" {
		resputil.FailStatus(w, http.StatusBadRequest, CodeInvalidRequest, "domain is required")
		return
	}
	rg, valid := service.ParseRange(r.URL.Query().Get("range"))
	if !valid {
		resputil.FailStatus(w, http.StatusBadRequest, CodeInvalidRequest, "invalid range")
		return
	}
	paths, err := h.svc.DomainStats.DomainPaths(domain, rg)
	if err != nil {
		fail(w, r, err)
		return
	}
	ok(w, map[string]any{"domain": domain, "range": rg, "paths": paths})
}

func (h *Handler) DomainTrend(w http.ResponseWriter, r *http.Request) {
	days := 30
	if v, err := strconv.Atoi(r.URL.Query().Get("days")); err == nil {
		days = min(max(v, 1), 90)
	}
	series, err := h.svc.DomainStats.DailySeries(days)
	if err != nil {
		fail(w, r, err)
		return
	}
	ok(w, map[string]any{"days": days, "series": series})
}

func (h *Handler) SetDomainBlock(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Domain  string `json:"domain"`
		Blocked bool   `json:"blocked"`
		Reason  string `json:"reason"`
	}
	if !decode(w, r, &in) {
		return
	}
	domain, err := h.svc.DomainStats.SetBlocked(in.Domain, in.Blocked, in.Reason)
	if err != nil {
		fail(w, r, err)
		return
	}
	ok(w, map[string]any{"domain": domain, "blocked": in.Blocked})
}

func (h *Handler) ListBlocked(w http.ResponseWriter, r *http.Request) {
	rows, err := h.svc.DomainStats.ListBlocked()
	if err != nil {
		fail(w, r, err)
		return
	}
	out := make([]BlockedView, 0, len(rows))
	for _, b := range rows {
		out = append(out, blockedView(b))
	}
	ok(w, out)
}

func blockedView(b model.BlockedDomain) BlockedView {
	return BlockedView{ID: b.ID, Domain: b.Domain, Reason: b.Reason, CreatedAt: rfc3339(b.CreatedAt)}
}
