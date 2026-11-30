package service

import (
	"encoding/json"
	"strings"
	"time"

	"random-api-go/database"
	"random-api-go/model"

	"gorm.io/gorm"
)

// 后台对端点 / 数据源 / 替换规则的增删改。写操作一律硬删除, 完成后重建内存快照

// reservedPrefixes 不能作为端点路径的首段, 否则会与接口、后台页面或前端静态资源冲突
var reservedPrefixes = map[string]bool{
	"api": true, "admin": true, "assets": true, "__spa-fallback.html": true,
	"favicon.ico": true, "robots.txt": true, "sitemap.xml": true,
}

// EndpointInput 新建 / 修改端点
type EndpointInput struct {
	Name           string `json:"name"`
	URL            string `json:"url"`
	Description    string `json:"description"`
	IsActive       *bool  `json:"isActive"`
	ShowOnHomepage *bool  `json:"showOnHomepage"`
}

// SortItem 端点排序项
type SortItem struct {
	ID        uint `json:"id"`
	SortOrder int  `json:"sortOrder"`
}

// SourceInput 新建 / 修改数据源; config 是 JSON 字符串 (manual 也可以是逐行文本)
type SourceInput struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Config   string `json:"config"`
	IsActive *bool  `json:"isActive"`
}

// RuleInput 新建 / 修改替换规则; endpointId 为空表示全局规则
type RuleInput struct {
	Name       string `json:"name"`
	EndpointID *uint  `json:"endpointId"`
	FromURL    string `json:"fromUrl"`
	ToURL      string `json:"toUrl"`
	IsActive   *bool  `json:"isActive"`
}

// EndpointWithSources 端点及其全部数据源 (含停用)
type EndpointWithSources struct {
	Endpoint model.APIEndpoint
	Sources  []model.DataSource
}

// RuleWithEndpoint 规则及所属端点名称
type RuleWithEndpoint struct {
	model.URLReplaceRule
	EndpointName *string
}

func boolOr(v *bool, def bool) bool {
	if v == nil {
		return def
	}
	return *v
}

// NormalizeURL 去首尾空白与斜杠; 只允许字母数字与 `-_./`, 不能命中保留前缀
func NormalizeURL(raw string) (string, error) {
	u := strings.Trim(strings.TrimSpace(raw), "/")
	if u == "" {
		return "", invalid("url is required")
	}
	for _, r := range u {
		ok := r < 128 && (r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("-_./", r))
		if !ok {
			return "", invalid("url may only contain letters, digits, - _ . /")
		}
	}
	if strings.Contains(u, "//") {
		return "", invalid("url may only contain letters, digits, - _ . /")
	}
	for _, seg := range strings.Split(u, "/") {
		if seg == "." || seg == ".." {
			return "", invalid("url may only contain letters, digits, - _ . /")
		}
	}
	first, _, _ := strings.Cut(u, "/")
	if reservedPrefixes[strings.ToLower(first)] {
		return "", invalid("url uses a reserved prefix")
	}
	return u, nil
}

func validateEndpoint(in EndpointInput) (name, url string, err error) {
	name = strings.TrimSpace(in.Name)
	if name == "" {
		return "", "", invalid("name is required")
	}
	url, err = NormalizeURL(in.URL)
	return name, url, err
}

func (s *Services) ListEndpoints() ([]EndpointWithSources, error) {
	var endpoints []model.APIEndpoint
	if err := database.DB.Order("sort_order ASC, created_at DESC").Find(&endpoints).Error; err != nil {
		return nil, err
	}
	var sources []model.DataSource
	if err := database.DB.Order("created_at DESC").Find(&sources).Error; err != nil {
		return nil, err
	}
	byEndpoint := make(map[uint][]model.DataSource)
	for _, src := range sources {
		byEndpoint[src.EndpointID] = append(byEndpoint[src.EndpointID], src)
	}
	out := make([]EndpointWithSources, 0, len(endpoints))
	for _, e := range endpoints {
		out = append(out, EndpointWithSources{Endpoint: e, Sources: byEndpoint[e.ID]})
	}
	return out, nil
}

func (s *Services) GetEndpoint(id uint) (*model.APIEndpoint, error) {
	var e model.APIEndpoint
	if err := database.DB.First(&e, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, notFound("endpoint not found")
		}
		return nil, err
	}
	return &e, nil
}

func (s *Services) CreateEndpoint(in EndpointInput) (*model.APIEndpoint, error) {
	name, url, err := validateEndpoint(in)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	var id uint
	// 新端点排在最后; 用原生 SQL 避免 GORM 对带 default 的 bool 零值省略字段
	err = database.DB.Raw(`INSERT INTO api_endpoints (name, url, description, is_active, show_on_homepage, sort_order, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, (SELECT COALESCE(MAX(sort_order), 0) + 1 FROM api_endpoints WHERE deleted_at IS NULL), ?, ?)
		RETURNING id`, name, url, strings.TrimSpace(in.Description), boolOr(in.IsActive, true), boolOr(in.ShowOnHomepage, true), now, now).
		Scan(&id).Error
	if err != nil {
		return nil, writeErr(err, "endpoint name or url already exists")
	}
	if err := s.Catalog.Reload(); err != nil {
		return nil, err
	}
	return s.GetEndpoint(id)
}

func (s *Services) UpdateEndpoint(id uint, in EndpointInput) (*model.APIEndpoint, error) {
	name, url, err := validateEndpoint(in)
	if err != nil {
		return nil, err
	}
	res := database.DB.Model(&model.APIEndpoint{}).Where("id = ?", id).Updates(map[string]any{
		"name": name, "url": url, "description": strings.TrimSpace(in.Description),
		"is_active": boolOr(in.IsActive, true), "show_on_homepage": boolOr(in.ShowOnHomepage, true),
		"updated_at": time.Now(),
	})
	if res.Error != nil {
		return nil, writeErr(res.Error, "endpoint name or url already exists")
	}
	if res.RowsAffected == 0 {
		return nil, notFound("endpoint not found")
	}
	if err := s.Catalog.Reload(); err != nil {
		return nil, err
	}
	return s.GetEndpoint(id)
}

// DeleteEndpoint 删除端点及其数据源、专属替换规则
func (s *Services) DeleteEndpoint(id uint) error {
	var sourceIDs []uint
	if err := database.DB.Model(&model.DataSource{}).Where("endpoint_id = ?", id).Pluck("id", &sourceIDs).Error; err != nil {
		return err
	}
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		res := tx.Unscoped().Delete(&model.APIEndpoint{}, id)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return notFound("endpoint not found")
		}
		if err := tx.Unscoped().Where("endpoint_id = ?", id).Delete(&model.DataSource{}).Error; err != nil {
			return err
		}
		return tx.Unscoped().Where("endpoint_id = ?", id).Delete(&model.URLReplaceRule{}).Error
	})
	if err != nil {
		return err
	}
	for _, sid := range sourceIDs {
		s.Cache.Invalidate(sid)
	}
	return s.Catalog.Reload()
}

func (s *Services) ReorderEndpoints(items []SortItem) error {
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		for _, it := range items {
			if err := tx.Model(&model.APIEndpoint{}).Where("id = ?", it.ID).Update("sort_order", it.SortOrder).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	return s.Catalog.Reload()
}

// prepareSource 校验输入并解析出最终入库的 config (引用对接配置时已合并连接字段)
func (s *Services) prepareSource(in SourceInput) (name, kind, cfg string, err error) {
	name = strings.TrimSpace(in.Name)
	if name == "" {
		return "", "", "", invalid("name is required")
	}
	kind = in.Type
	if !ValidType(kind) {
		return "", "", "", invalid("unsupported data source type")
	}
	if strings.TrimSpace(in.Config) == "" {
		return "", "", "", invalid("config is required")
	}
	cfg, err = s.resolveSourceConfig(kind, in.Config)
	if err != nil {
		return "", "", "", err
	}
	return name, kind, cfg, validateSourceConfig(kind, cfg)
}

func validateSourceConfig(kind, raw string) error {
	bad := invalid("config does not match data source type")
	switch kind {
	case TypeLankong:
		var c model.LankongConfig
		if json.Unmarshal([]byte(raw), &c) != nil {
			return bad
		}
		if strings.TrimSpace(c.APIToken) == "" || len(c.AlbumIDs) == 0 {
			return invalid("lankong config requires api_token and album_ids")
		}
	case TypeAPIGet, TypeAPIPost:
		var c model.APIConfig
		if json.Unmarshal([]byte(raw), &c) != nil {
			return bad
		}
		if !strings.HasPrefix(c.URL, "http://") && !strings.HasPrefix(c.URL, "https://") {
			return invalid("api config requires an http(s) url")
		}
	case TypeEndpoint:
		var c model.EndpointConfig
		if json.Unmarshal([]byte(raw), &c) != nil {
			return bad
		}
		if len(c.EndpointIDs) == 0 {
			return invalid("endpoint config requires endpoint_ids")
		}
	case TypeS3:
		var c model.S3Config
		if json.Unmarshal([]byte(raw), &c) != nil {
			return bad
		}
		if strings.TrimSpace(c.Endpoint) == "" || strings.TrimSpace(c.BucketName) == "" {
			return invalid("s3 config requires endpoint and bucket_name")
		}
	}
	return nil
}

func (s *Services) ListSources(endpointID uint) ([]model.DataSource, error) {
	var rows []model.DataSource
	err := database.DB.Where("endpoint_id = ?", endpointID).Order("created_at DESC").Find(&rows).Error
	return rows, err
}

func (s *Services) GetSource(id uint) (*model.DataSource, error) {
	var r model.DataSource
	if err := database.DB.First(&r, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, notFound("data source not found")
		}
		return nil, err
	}
	return &r, nil
}

func (s *Services) CreateSource(endpointID uint, in SourceInput) (*model.DataSource, error) {
	name, kind, cfg, err := s.prepareSource(in)
	if err != nil {
		return nil, err
	}
	if _, err := s.GetEndpoint(endpointID); err != nil {
		return nil, err
	}
	active := boolOr(in.IsActive, true)
	now := time.Now()
	var id uint
	err = database.DB.Raw(`INSERT INTO data_sources (endpoint_id, name, type, config, is_active, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?) RETURNING id`, endpointID, name, kind, cfg, active, now, now).Scan(&id).Error
	if err != nil {
		return nil, err
	}
	if err := s.afterSourceChange(SourceRef{ID: id, Type: kind, Config: cfg}, active); err != nil {
		return nil, err
	}
	return s.GetSource(id)
}

func (s *Services) UpdateSource(id uint, in SourceInput) (*model.DataSource, error) {
	name, kind, cfg, err := s.prepareSource(in)
	if err != nil {
		return nil, err
	}
	active := boolOr(in.IsActive, true)
	res := database.DB.Model(&model.DataSource{}).Where("id = ?", id).Updates(map[string]any{
		"name": name, "type": kind, "config": cfg, "is_active": active, "updated_at": time.Now(),
	})
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, notFound("data source not found")
	}
	if err := s.afterSourceChange(SourceRef{ID: id, Type: kind, Config: cfg}, active); err != nil {
		return nil, err
	}
	return s.GetSource(id)
}

func (s *Services) DeleteSource(id uint) error {
	res := database.DB.Unscoped().Delete(&model.DataSource{}, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return notFound("data source not found")
	}
	s.Cache.Invalidate(id)
	return s.Catalog.Reload()
}

// SyncSource 立即重新拉取列表型数据源并等待完成; 实时类型无需同步, 直接返回
func (s *Services) SyncSource(id uint) (*model.DataSource, error) {
	row, err := s.GetSource(id)
	if err != nil {
		return nil, err
	}
	if IsRealtime(row.Type) || !ValidType(row.Type) {
		return row, nil
	}
	urls, err := s.Cache.Load(SourceRef{ID: row.ID, Type: row.Type, Config: row.Config}, true)
	if err != nil {
		return nil, upstream(err.Error())
	}
	if len(urls) == 0 {
		return nil, upstream("data source returned no url")
	}
	return s.GetSource(id)
}

// afterSourceChange 旧缓存作废、快照重建, 启用的列表型数据源后台预热
func (s *Services) afterSourceChange(ref SourceRef, active bool) error {
	s.Cache.Invalidate(ref.ID)
	if err := s.Catalog.Reload(); err != nil {
		return err
	}
	if active && !IsRealtime(ref.Type) {
		s.Cache.Refresh(ref)
	}
	return nil
}

func (s *Services) validateRule(in RuleInput) (*uint, error) {
	if strings.TrimSpace(in.Name) == "" {
		return nil, invalid("name is required")
	}
	if in.FromURL == "" {
		return nil, invalid("fromUrl is required")
	}
	if in.EndpointID == nil || *in.EndpointID == 0 {
		return nil, nil
	}
	if _, err := s.GetEndpoint(*in.EndpointID); err != nil {
		return nil, err
	}
	return in.EndpointID, nil
}

const ruleSelect = `SELECT r.*, e.name AS endpoint_name FROM url_replace_rules r
	LEFT JOIN api_endpoints e ON e.id = r.endpoint_id AND e.deleted_at IS NULL
	WHERE r.deleted_at IS NULL`

func (s *Services) ListRules() ([]RuleWithEndpoint, error) {
	var rows []RuleWithEndpoint
	err := database.DB.Raw(ruleSelect + " ORDER BY r.created_at DESC").Scan(&rows).Error
	return rows, err
}

func (s *Services) getRule(id uint) (*RuleWithEndpoint, error) {
	var rows []RuleWithEndpoint
	if err := database.DB.Raw(ruleSelect+" AND r.id = ?", id).Scan(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, notFound("rule not found")
	}
	return &rows[0], nil
}

func (s *Services) CreateRule(in RuleInput) (*RuleWithEndpoint, error) {
	endpointID, err := s.validateRule(in)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	var id uint
	err = database.DB.Raw(`INSERT INTO url_replace_rules (endpoint_id, name, from_url, to_url, is_active, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?) RETURNING id`, endpointID, strings.TrimSpace(in.Name), in.FromURL, in.ToURL,
		boolOr(in.IsActive, true), now, now).Scan(&id).Error
	if err != nil {
		return nil, err
	}
	if err := s.Catalog.Reload(); err != nil {
		return nil, err
	}
	return s.getRule(id)
}

func (s *Services) UpdateRule(id uint, in RuleInput) (*RuleWithEndpoint, error) {
	endpointID, err := s.validateRule(in)
	if err != nil {
		return nil, err
	}
	res := database.DB.Model(&model.URLReplaceRule{}).Where("id = ?", id).Updates(map[string]any{
		"endpoint_id": endpointID, "name": strings.TrimSpace(in.Name), "from_url": in.FromURL,
		"to_url": in.ToURL, "is_active": boolOr(in.IsActive, true), "updated_at": time.Now(),
	})
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, notFound("rule not found")
	}
	if err := s.Catalog.Reload(); err != nil {
		return nil, err
	}
	return s.getRule(id)
}

func (s *Services) DeleteRule(id uint) error {
	res := database.DB.Unscoped().Delete(&model.URLReplaceRule{}, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return notFound("rule not found")
	}
	return s.Catalog.Reload()
}
