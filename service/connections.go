package service

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"

	"random-api-go/database"
	"random-api-go/model"

	"gorm.io/gorm"
)

// 可复用的对接配置 (兰空图床 / S3 连接信息)。
//
// 数据源在 config 里用 connection_id 引用对接配置, 只保留自身参数 (相册 ID、目录、后缀);
// 保存时把对接配置的连接字段合并写入数据源 config, 拉取逻辑直接读完整 config, 无需感知引用。
// 对接配置修改后同步改写所有引用它的数据源并后台重新拉取。

// connectionRefKey 数据源 config 中引用对接配置的键
const connectionRefKey = "connection_id"

var (
	lankongKeys = []string{"api_token", "base_url"}
	s3Keys      = []string{"endpoint", "bucket_name", "region", "access_key_id", "secret_access_key",
		"list_objects_version", "use_path_style", "remove_bucket", "custom_domain"}
)

// providedKeys 对接配置提供给数据源的键 (snake_case, 与数据源 config 一致)
func providedKeys(kind string) []string {
	switch kind {
	case TypeLankong:
		return lankongKeys
	case TypeS3:
		return s3Keys
	}
	return nil
}

// ConnectionConfig 对接配置内容; 以 camelCase JSON 存库并直接用于接口
type ConnectionConfig struct {
	APIToken           string `json:"apiToken"`
	BaseURL            string `json:"baseUrl"`
	Endpoint           string `json:"endpoint"`
	BucketName         string `json:"bucketName"`
	Region             string `json:"region"`
	AccessKeyID        string `json:"accessKeyId"`
	SecretAccessKey    string `json:"secretAccessKey"`
	ListObjectsVersion string `json:"listObjectsVersion"`
	UsePathStyle       bool   `json:"usePathStyle"`
	RemoveBucket       bool   `json:"removeBucket"`
	CustomDomain       string `json:"customDomain"`
}

func (c ConnectionConfig) trimmed() ConnectionConfig {
	for _, f := range []*string{&c.APIToken, &c.BaseURL, &c.Endpoint, &c.BucketName, &c.Region,
		&c.AccessKeyID, &c.SecretAccessKey, &c.ListObjectsVersion, &c.CustomDomain} {
		*f = strings.TrimSpace(*f)
	}
	return c
}

// Secret 该类型的密钥字段
func (c ConnectionConfig) Secret(kind string) string {
	switch kind {
	case TypeLankong:
		return c.APIToken
	case TypeS3:
		return c.SecretAccessKey
	}
	return ""
}

func (c *ConnectionConfig) setSecret(kind, v string) {
	switch kind {
	case TypeLankong:
		c.APIToken = v
	case TypeS3:
		c.SecretAccessKey = v
	}
}

// ClearSecrets 去掉密钥, 用于回显
func (c *ConnectionConfig) ClearSecrets() {
	c.APIToken = ""
	c.SecretAccessKey = ""
}

// sourceFields 写入数据源 config 的字段 (snake_case)
func (c ConnectionConfig) sourceFields(kind string) map[string]any {
	switch kind {
	case TypeLankong:
		return map[string]any{"api_token": c.APIToken, "base_url": c.BaseURL}
	case TypeS3:
		version := c.ListObjectsVersion
		if version == "" {
			version = "v2"
		}
		return map[string]any{
			"endpoint": c.Endpoint, "bucket_name": c.BucketName, "region": c.Region,
			"access_key_id": c.AccessKeyID, "secret_access_key": c.SecretAccessKey,
			"list_objects_version": version, "use_path_style": c.UsePathStyle,
			"remove_bucket": c.RemoveBucket, "custom_domain": c.CustomDomain,
		}
	}
	return nil
}

// connectionFromSource 从数据源 config 提取连接字段, 用于导入
func connectionFromSource(kind string, m map[string]any) ConnectionConfig {
	s := func(k string) string { v, _ := m[k].(string); return v }
	b := func(k string) bool { v, _ := m[k].(bool); return v }
	if kind == TypeLankong {
		return ConnectionConfig{APIToken: s("api_token"), BaseURL: s("base_url")}.trimmed()
	}
	return ConnectionConfig{
		Endpoint: s("endpoint"), BucketName: s("bucket_name"), Region: s("region"),
		AccessKeyID: s("access_key_id"), SecretAccessKey: s("secret_access_key"),
		ListObjectsVersion: s("list_objects_version"), UsePathStyle: b("use_path_style"),
		RemoveBucket: b("remove_bucket"), CustomDomain: s("custom_domain"),
	}.trimmed()
}

// identity 同类型下判断两份配置是否指向同一个连接
func (c ConnectionConfig) identity(kind string) string {
	if kind == TypeLankong {
		return c.BaseURL + "|" + c.APIToken
	}
	return fmt.Sprintf("%s|%s|%s|%s|%t", c.Endpoint, c.BucketName, c.AccessKeyID, c.CustomDomain, c.UsePathStyle)
}

func validateConnection(kind string, c ConnectionConfig) error {
	switch kind {
	case TypeLankong:
		if c.APIToken == "" {
			return invalid("lankong connection requires api_token")
		}
	case TypeS3:
		if c.Endpoint == "" || c.BucketName == "" || c.AccessKeyID == "" || c.SecretAccessKey == "" {
			return invalid("s3 connection requires endpoint, bucket and keys")
		}
	}
	return nil
}

func parseConnectionKind(raw string) (string, error) {
	if raw == TypeLankong || raw == TypeS3 {
		return raw, nil
	}
	return "", invalid("unsupported connection kind")
}

// ParsedConfig 解析存库的连接配置; 损坏时为零值
func ParsedConfig(c *model.Connection) ConnectionConfig {
	var cfg ConnectionConfig
	_ = json.Unmarshal([]byte(c.Config), &cfg)
	return cfg
}

// ConnectionWithUsage 对接配置及引用它的数据源数
type ConnectionWithUsage struct {
	Row    model.Connection
	UsedBy int64
}

// ConnectionInput 新建 / 修改对接配置的请求体
type ConnectionInput struct {
	Name   string           `json:"name"`
	Kind   string           `json:"kind"`
	Config ConnectionConfig `json:"config"`
}

func parseObject(raw string) (map[string]any, bool) {
	var m map[string]any
	if err := json.Unmarshal([]byte(raw), &m); err != nil || m == nil {
		return nil, false
	}
	return m, true
}

func encodeObject(m map[string]any) string {
	b, _ := json.Marshal(m)
	return string(b)
}

// refID 数据源 config 中的引用 id
func refID(m map[string]any) (uint, bool) {
	v, ok := m[connectionRefKey].(float64)
	if !ok || v <= 0 || v != float64(uint(v)) {
		return 0, false
	}
	return uint(v), true
}

// resolveSourceConfig 数据源保存前调用: 引用了对接配置时把连接字段合并进 config, 否则原样返回
func (s *Services) resolveSourceConfig(kind, raw string) (string, error) {
	if providedKeys(kind) == nil {
		return raw, nil
	}
	m, ok := parseObject(raw)
	if !ok {
		return raw, nil
	}
	id, ok := refID(m)
	if !ok {
		delete(m, connectionRefKey)
		return encodeObject(m), nil
	}
	conn, err := s.GetConnection(id)
	if err != nil {
		return "", err
	}
	if conn.Kind != kind {
		return "", invalid("connection kind does not match data source type")
	}
	for k, v := range ParsedConfig(conn).sourceFields(kind) {
		m[k] = v
	}
	return encodeObject(m), nil
}

// StripForView 对外展示数据源时去掉由对接配置提供的字段 (含密钥), 表单只看到数据源自身参数
func StripForView(kind, raw string) (string, *uint) {
	keys := providedKeys(kind)
	if keys == nil {
		return raw, nil
	}
	m, ok := parseObject(raw)
	if !ok {
		return raw, nil
	}
	id, ok := refID(m)
	if !ok {
		return raw, nil
	}
	for _, k := range keys {
		delete(m, k)
	}
	return encodeObject(m), &id
}

// connectionUsage 每个对接配置被多少数据源引用
func connectionUsage() (map[uint]int64, error) {
	var rows []struct {
		CID   uint
		Count int64
	}
	err := database.DB.Raw(`SELECT CAST(json_extract(config, '$.connection_id') AS INTEGER) AS c_id, COUNT(*) AS count
		FROM data_sources
		WHERE deleted_at IS NULL AND type IN ('lankong', 's3') AND json_valid(config)
		  AND json_extract(config, '$.connection_id') IS NOT NULL
		GROUP BY c_id`).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make(map[uint]int64, len(rows))
	for _, r := range rows {
		out[r.CID] = r.Count
	}
	return out, nil
}

func (s *Services) ListConnections() ([]ConnectionWithUsage, error) {
	var rows []model.Connection
	if err := database.DB.Order("kind, name").Find(&rows).Error; err != nil {
		return nil, err
	}
	used, err := connectionUsage()
	if err != nil {
		return nil, err
	}
	out := make([]ConnectionWithUsage, 0, len(rows))
	for _, r := range rows {
		out = append(out, ConnectionWithUsage{Row: r, UsedBy: used[r.ID]})
	}
	return out, nil
}

func (s *Services) GetConnection(id uint) (*model.Connection, error) {
	var c model.Connection
	if err := database.DB.First(&c, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, notFound("connection not found")
		}
		return nil, err
	}
	return &c, nil
}

func (s *Services) connectionWithUsage(id uint) (*ConnectionWithUsage, error) {
	c, err := s.GetConnection(id)
	if err != nil {
		return nil, err
	}
	used, err := connectionUsage()
	if err != nil {
		return nil, err
	}
	return &ConnectionWithUsage{Row: *c, UsedBy: used[id]}, nil
}

func (s *Services) CreateConnection(in ConnectionInput) (*ConnectionWithUsage, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, invalid("name is required")
	}
	kind, err := parseConnectionKind(in.Kind)
	if err != nil {
		return nil, err
	}
	cfg := in.Config.trimmed()
	if err := validateConnection(kind, cfg); err != nil {
		return nil, err
	}
	id, err := insertConnection(database.DB, name, kind, cfg)
	if err != nil {
		return nil, err
	}
	return s.connectionWithUsage(id)
}

func insertConnection(db *gorm.DB, name, kind string, cfg ConnectionConfig) (uint, error) {
	raw, _ := json.Marshal(cfg)
	row := model.Connection{Name: name, Kind: kind, Config: string(raw)}
	if err := db.Create(&row).Error; err != nil {
		return 0, writeErr(err, "connection name already exists")
	}
	return row.ID, nil
}

// UpdateConnection 密钥留空表示沿用原值; 成功后改写所有引用它的数据源
func (s *Services) UpdateConnection(id uint, in ConnectionInput) (*ConnectionWithUsage, error) {
	current, err := s.GetConnection(id)
	if err != nil {
		return nil, err
	}
	kind, err := parseConnectionKind(current.Kind)
	if err != nil {
		return nil, err
	}
	if in.Kind != kind {
		return nil, invalid("connection kind cannot be changed")
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, invalid("name is required")
	}
	cfg := in.Config.trimmed()
	if cfg.Secret(kind) == "" {
		cfg.setSecret(kind, ParsedConfig(current).Secret(kind))
	}
	if err := validateConnection(kind, cfg); err != nil {
		return nil, err
	}
	raw, _ := json.Marshal(cfg)
	if err := database.DB.Model(&model.Connection{}).Where("id = ?", id).
		Updates(map[string]any{"name": name, "config": string(raw), "updated_at": time.Now()}).Error; err != nil {
		return nil, writeErr(err, "connection name already exists")
	}
	if err := s.propagateConnection(id, kind, cfg); err != nil {
		return nil, err
	}
	return s.connectionWithUsage(id)
}

// propagateConnection 把对接配置的最新连接字段写入所有引用它的数据源, 并后台重新拉取
func (s *Services) propagateConnection(id uint, kind string, cfg ConnectionConfig) error {
	var rows []model.DataSource
	if err := database.DB.Where(`type = ? AND json_valid(config)
		AND CAST(json_extract(config, '$.connection_id') AS INTEGER) = ?`, kind, id).Find(&rows).Error; err != nil {
		return err
	}
	if len(rows) == 0 {
		return nil
	}
	fields := cfg.sourceFields(kind)
	var refreshed []model.DataSource
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		for _, r := range rows {
			m, ok := parseObject(r.Config)
			if !ok {
				continue
			}
			for k, v := range fields {
				m[k] = v
			}
			r.Config = encodeObject(m)
			if err := tx.Model(&model.DataSource{}).Where("id = ?", r.ID).
				Updates(map[string]any{"config": r.Config, "updated_at": time.Now()}).Error; err != nil {
				return err
			}
			refreshed = append(refreshed, r)
		}
		return nil
	})
	if err != nil {
		return err
	}
	if err := s.Catalog.Reload(); err != nil {
		return err
	}
	for _, r := range refreshed {
		s.Cache.Invalidate(r.ID)
		if r.IsActive {
			s.Cache.Refresh(SourceRef{ID: r.ID, Type: r.Type, Config: r.Config})
		}
	}
	return nil
}

func (s *Services) DeleteConnection(id uint) error {
	c, err := s.connectionWithUsage(id)
	if err != nil {
		return err
	}
	if c.UsedBy > 0 {
		return conflict("connection is used by data sources")
	}
	return database.DB.Delete(&model.Connection{}, id).Error
}

// ImportResult 导入结果
type ImportResult struct {
	Created int `json:"created"`
	Linked  int `json:"linked"`
}

// ImportConnections 从未引用对接配置的兰空 / S3 数据源中提取连接信息: 相同连接归并为一个对接配置
// (已存在相同的直接复用), 并把这些数据源改为引用它。数据源实际生效的配置不变, 无需重新拉取
func (s *Services) ImportConnections() (*ImportResult, error) {
	var sources []model.DataSource
	if err := database.DB.Where("type IN ?", []string{TypeLankong, TypeS3}).Order("id").Find(&sources).Error; err != nil {
		return nil, err
	}
	var existing []model.Connection
	if err := database.DB.Find(&existing).Error; err != nil {
		return nil, err
	}

	type key struct{ kind, identity string }
	byIdentity := make(map[key]uint)
	names := make(map[string]bool)
	for _, c := range existing {
		names[c.Name] = true
		if c.Kind == TypeLankong || c.Kind == TypeS3 {
			byIdentity[key{c.Kind, ParsedConfig(&c).identity(c.Kind)}] = c.ID
		}
	}

	result := &ImportResult{}
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		for _, src := range sources {
			m, ok := parseObject(src.Config)
			if !ok {
				continue
			}
			if _, ok := refID(m); ok {
				continue
			}
			cfg := connectionFromSource(src.Type, m)
			if validateConnection(src.Type, cfg) != nil {
				continue
			}
			k := key{src.Type, cfg.identity(src.Type)}
			connID, ok := byIdentity[k]
			if !ok {
				id, err := insertConnection(tx, uniqueName(names, defaultConnectionName(src.Type, cfg)), src.Type, cfg)
				if err != nil {
					return err
				}
				connID = id
				byIdentity[k] = id
				result.Created++
			}
			m[connectionRefKey] = connID
			if err := tx.Model(&model.DataSource{}).Where("id = ?", src.ID).
				Updates(map[string]any{"config": encodeObject(m), "updated_at": time.Now()}).Error; err != nil {
				return err
			}
			result.Linked++
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if result.Linked > 0 {
		if err := s.Catalog.Reload(); err != nil {
			return nil, err
		}
		// config 文本变了, 缓存摘要随之失效; 内容不变, 直接用新摘要重新登记旧列表
		s.Cache.rehash(s.Catalog.Snapshot().AllListSources())
	}
	return result, nil
}

func defaultConnectionName(kind string, c ConnectionConfig) string {
	if kind == TypeLankong {
		host := "img.czl.net"
		if u, err := url.Parse(c.BaseURL); err == nil && u.Hostname() != "" {
			host = u.Hostname()
		}
		return "兰空 · " + host
	}
	return "S3 · " + c.BucketName
}

func uniqueName(taken map[string]bool, base string) string {
	name := base
	for n := 2; taken[name]; n++ {
		name = fmt.Sprintf("%s (%d)", base, n)
	}
	taken[name] = true
	return name
}
