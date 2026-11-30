package service

import (
	"log"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"

	"random-api-go/database"
	"random-api-go/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// 来源域名统计与 Referer 黑名单。
// 请求按 (domain, path) 在内存累加, 每分钟批量 upsert 到 domain_stats (累计) 与 daily_domain_stats (按日, 日期为 `YYYY-MM-DD`);
// 查询时把尚未落库的内存部分合并进结果。黑名单整表加载到内存, 修改后重载。

const (
	DomainDirect  = "direct"
	DomainUnknown = "unknown"
	topN          = 30
	retentionDays = 90
	dateLayout    = "2006-01-02"
)

// StatsRange 统计时间范围
type StatsRange string

const (
	RangeDay   StatsRange = "24h"
	RangeWeek  StatsRange = "7d"
	RangeMonth StatsRange = "30d"
	RangeTotal StatsRange = "total"
)

// ParseRange 空串视为 24h; 非法返回 false
func ParseRange(raw string) (StatsRange, bool) {
	switch StatsRange(raw) {
	case "":
		return RangeDay, true
	case RangeDay, RangeWeek, RangeMonth, RangeTotal:
		return StatsRange(raw), true
	}
	return "", false
}

func (r StatsRange) days() int {
	switch r {
	case RangeDay:
		return 1
	case RangeWeek:
		return 7
	case RangeMonth:
		return 30
	}
	return 0
}

// DomainCount 域名维度计数
type DomainCount struct {
	Domain    string `json:"domain"`
	Count     uint64 `json:"count"`
	IsBlocked bool   `json:"isBlocked"`
	// Blockable direct / unknown 是占位来源, 不能禁用
	Blockable bool `json:"blockable"`
}

// PathCount 路径维度计数
type PathCount struct {
	Path  string `json:"path"`
	Count uint64 `json:"count"`
}

// DailyPoint 单日总量
type DailyPoint struct {
	Date  string `json:"date"`
	Count uint64 `json:"count"`
}

// Summary 各时间范围的总访问量
type Summary struct {
	Today uint64 `json:"today"`
	Week  uint64 `json:"week"`
	Month uint64 `json:"month"`
	Total uint64 `json:"total"`
}

type domainPathKey struct {
	Domain string
	Path   string
}

type domainBatch struct {
	Count    uint64
	LastSeen time.Time
}

// DomainStatsService 域名统计服务
type DomainStatsService struct {
	mu      sync.Mutex
	pending map[domainPathKey]*domainBatch

	blockMu sync.RWMutex
	blocked map[string]struct{}
}

// NewDomainStatsService 加载黑名单并启动每分钟落盘、每日清理
func NewDomainStatsService() (*DomainStatsService, error) {
	s := &DomainStatsService{
		pending: make(map[domainPathKey]*domainBatch),
		blocked: make(map[string]struct{}),
	}
	if err := s.reloadBlocked(); err != nil {
		return nil, err
	}
	go s.runPeriodic()
	return s, nil
}

func today() string { return time.Now().Format(dateLayout) }

// dayOffset 今天往前 n 天的日期
func dayOffset(n int) string { return time.Now().AddDate(0, 0, -n).Format(dateLayout) }

// ExtractDomain 从 Referer 取主机名 (小写); 无 Referer 为 direct, 解析不出主机为 unknown
func ExtractDomain(referer string) string {
	referer = strings.TrimSpace(referer)
	if referer == "" {
		return DomainDirect
	}
	u, err := url.Parse(referer)
	if err != nil || u.Hostname() == "" {
		return DomainUnknown
	}
	return strings.ToLower(u.Hostname())
}

func blockable(domain string) bool {
	return domain != DomainDirect && domain != DomainUnknown
}

// IsBlocked 指定域名是否被禁用
func (s *DomainStatsService) IsBlocked(domain string) bool {
	s.blockMu.RLock()
	defer s.blockMu.RUnlock()
	_, ok := s.blocked[domain]
	return ok
}

func (s *DomainStatsService) reloadBlocked() error {
	var rows []model.BlockedDomain
	if err := database.DB.Find(&rows).Error; err != nil {
		return err
	}
	next := make(map[string]struct{}, len(rows))
	for _, r := range rows {
		next[strings.ToLower(r.Domain)] = struct{}{}
	}
	s.blockMu.Lock()
	s.blocked = next
	s.blockMu.Unlock()
	return nil
}

// SetBlocked 禁用 / 解禁来源域名, 返回规范化后的域名
func (s *DomainStatsService) SetBlocked(domain string, blocked bool, reason string) (string, error) {
	domain = strings.ToLower(strings.TrimSpace(domain))
	if domain == "" {
		return "", invalid("domain is required")
	}
	if !blockable(domain) {
		return "", invalid("placeholder domain cannot be blocked")
	}
	if blocked {
		entry := model.BlockedDomain{Domain: domain, Reason: strings.TrimSpace(reason)}
		if err := database.DB.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "domain"}},
			DoUpdates: clause.AssignmentColumns([]string{"reason", "updated_at"}),
		}).Create(&entry).Error; err != nil {
			return "", err
		}
	} else if err := database.DB.Unscoped().Where("domain = ?", domain).Delete(&model.BlockedDomain{}).Error; err != nil {
		return "", err
	}
	return domain, s.reloadBlocked()
}

// ListBlocked 当前所有被禁用的域名
func (s *DomainStatsService) ListBlocked() ([]model.BlockedDomain, error) {
	var rows []model.BlockedDomain
	err := database.DB.Order("created_at DESC").Find(&rows).Error
	return rows, err
}

// Record 记录一次随机端点请求
func (s *DomainStatsService) Record(domain, path string) {
	key := domainPathKey{Domain: domain, Path: path}
	now := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	if b, ok := s.pending[key]; ok {
		b.Count++
		b.LastSeen = now
	} else {
		s.pending[key] = &domainBatch{Count: 1, LastSeen: now}
	}
}

func (s *DomainStatsService) runPeriodic() {
	flush := time.NewTicker(time.Minute)
	defer flush.Stop()
	cleanup := time.NewTicker(24 * time.Hour)
	defer cleanup.Stop()
	s.cleanup()
	for {
		select {
		case <-flush.C:
			if err := s.Flush(); err != nil {
				log.Printf("域名统计落盘失败: %v", err)
			}
		case <-cleanup.C:
			s.cleanup()
		}
	}
}

func (s *DomainStatsService) cleanup() {
	if err := database.DB.Unscoped().Where("date < ?", dayOffset(retentionDays)).Delete(&model.DailyDomainStats{}).Error; err != nil {
		log.Printf("清理旧的每日统计失败: %v", err)
	}
}

// Flush 把内存中的统计批量 upsert 到数据库; 失败时把数据放回内存等下次重试
func (s *DomainStatsService) Flush() error {
	s.mu.Lock()
	current := s.pending
	s.pending = make(map[domainPathKey]*domainBatch)
	s.mu.Unlock()
	if len(current) == 0 {
		return nil
	}

	day := today()
	now := time.Now()
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		for key, b := range current {
			if err := tx.Exec(`INSERT INTO domain_stats (domain, path, count, last_seen, created_at, updated_at)
				VALUES (?, ?, ?, ?, ?, ?)
				ON CONFLICT (domain, path) DO UPDATE SET count = count + excluded.count,
					last_seen = excluded.last_seen, updated_at = excluded.updated_at, deleted_at = NULL`,
				key.Domain, key.Path, b.Count, b.LastSeen, now, now).Error; err != nil {
				return err
			}
			if err := tx.Exec(`INSERT INTO daily_domain_stats (domain, path, date, count, created_at, updated_at)
				VALUES (?, ?, ?, ?, ?, ?)
				ON CONFLICT (date, domain, path) DO UPDATE SET count = count + excluded.count,
					updated_at = excluded.updated_at, deleted_at = NULL`,
				key.Domain, key.Path, day, b.Count, now, now).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		s.mu.Lock()
		for k, b := range current {
			if p, ok := s.pending[k]; ok {
				p.Count += b.Count
			} else {
				s.pending[k] = b
			}
		}
		s.mu.Unlock()
	}
	return err
}

// pendingCounts 尚未落库的内存计数, 按 domain 聚合; domain 非空时只取该域名并按 path 聚合
func (s *DomainStatsService) pendingCounts(domain string) map[string]uint64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make(map[string]uint64)
	for k, b := range s.pending {
		switch {
		case domain == "":
			out[k.Domain] += b.Count
		case k.Domain == domain:
			out[k.Path] += b.Count
		}
	}
	return out
}

// domainCounts 某时间范围内各域名的访问量 (含内存部分)
func (s *DomainStatsService) domainCounts(r StatsRange) (map[string]uint64, error) {
	var rows []struct {
		Domain string
		Count  uint64
	}
	var err error
	if days := r.days(); days > 0 {
		err = database.DB.Raw(`SELECT domain, SUM(count) AS count FROM daily_domain_stats
			WHERE date >= ? AND date <= ? AND deleted_at IS NULL GROUP BY domain`, dayOffset(days-1), today()).Scan(&rows).Error
	} else {
		err = database.DB.Raw(`SELECT domain, SUM(count) AS count FROM domain_stats
			WHERE deleted_at IS NULL GROUP BY domain`).Scan(&rows).Error
	}
	if err != nil {
		return nil, err
	}
	counts := make(map[string]uint64, len(rows))
	for _, row := range rows {
		counts[row.Domain] += row.Count
	}
	for d, c := range s.pendingCounts("") {
		counts[d] += c
	}
	return counts, nil
}

// TopDomains 某时间范围内访问量前 30 的来源域名
func (s *DomainStatsService) TopDomains(r StatsRange) ([]DomainCount, error) {
	counts, err := s.domainCounts(r)
	if err != nil {
		return nil, err
	}
	out := make([]DomainCount, 0, len(counts))
	for d, c := range counts {
		out = append(out, DomainCount{Domain: d, Count: c, IsBlocked: s.IsBlocked(d), Blockable: blockable(d)})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Domain < out[j].Domain
	})
	if len(out) > topN {
		out = out[:topN]
	}
	return out, nil
}

// Summary 今日 / 7 天 / 30 天 / 累计的总访问量
func (s *DomainStatsService) Summary() (Summary, error) {
	var out Summary
	for _, item := range []struct {
		r   StatsRange
		dst *uint64
	}{{RangeDay, &out.Today}, {RangeWeek, &out.Week}, {RangeMonth, &out.Month}, {RangeTotal, &out.Total}} {
		counts, err := s.domainCounts(item.r)
		if err != nil {
			return out, err
		}
		for _, c := range counts {
			*item.dst += c
		}
	}
	return out, nil
}

// DomainPaths 指定域名下的路径排行
func (s *DomainStatsService) DomainPaths(domain string, r StatsRange) ([]PathCount, error) {
	var rows []struct {
		Path  string
		Count uint64
	}
	var err error
	if days := r.days(); days > 0 {
		err = database.DB.Raw(`SELECT path, SUM(count) AS count FROM daily_domain_stats
			WHERE domain = ? AND date >= ? AND date <= ? AND deleted_at IS NULL GROUP BY path`,
			domain, dayOffset(days-1), today()).Scan(&rows).Error
	} else {
		err = database.DB.Raw(`SELECT path, SUM(count) AS count FROM domain_stats
			WHERE domain = ? AND deleted_at IS NULL GROUP BY path`, domain).Scan(&rows).Error
	}
	if err != nil {
		return nil, err
	}
	counts := make(map[string]uint64, len(rows))
	for _, row := range rows {
		counts[row.Path] += row.Count
	}
	for p, c := range s.pendingCounts(domain) {
		counts[p] += c
	}
	out := make([]PathCount, 0, len(counts))
	for p, c := range counts {
		out = append(out, PathCount{Path: p, Count: c})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Path < out[j].Path
	})
	return out, nil
}

// DailySeries 最近 N 天每日总量, 按日期升序, 缺数据的日子补 0
func (s *DomainStatsService) DailySeries(days int) ([]DailyPoint, error) {
	var rows []struct {
		Day   string
		Count uint64
	}
	if err := database.DB.Raw(`SELECT substr(date, 1, 10) AS day, SUM(count) AS count FROM daily_domain_stats
		WHERE date >= ? AND date <= ? AND deleted_at IS NULL GROUP BY day`, dayOffset(days-1), today()).Scan(&rows).Error; err != nil {
		return nil, err
	}
	bucket := make(map[string]uint64, len(rows))
	for _, row := range rows {
		bucket[row.Day] += row.Count
	}
	for _, c := range s.pendingCounts("") {
		bucket[today()] += c
	}
	out := make([]DailyPoint, 0, days)
	for i := days - 1; i >= 0; i-- {
		d := dayOffset(i)
		out = append(out, DailyPoint{Date: d, Count: bucket[d]})
	}
	return out, nil
}
