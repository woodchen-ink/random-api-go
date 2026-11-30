package database

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"random-api-go/model"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

// 配置缓存
var (
	configCache      = make(map[string]*CachedConfig)
	configCacheMutex sync.RWMutex
)

// CachedConfig 缓存的配置项
type CachedConfig struct {
	Value    string
	CachedAt time.Time
	CacheTTL time.Duration // 缓存生存时间
}

// Initialize 初始化数据库
func Initialize(dataDir string) error {
	// 确保数据目录存在
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return fmt.Errorf("failed to create data directory: %w", err)
	}

	dbPath := filepath.Join(dataDir, "data.db")
	// WAL 让读不阻塞写; busy_timeout 避免统计落盘与后台写入偶发 SQLITE_BUSY
	dsn := "file:" + filepath.ToSlash(dbPath) + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)"

	// 配置GORM
	config := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	}

	var err error
	DB, err = gorm.Open(sqlite.Open(dsn), config)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}

	// 获取底层的sql.DB来设置连接池参数
	sqlDB, err := DB.DB()
	if err != nil {
		return fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	// 设置连接池参数
	sqlDB.SetMaxOpenConns(1) // SQLite建议单连接
	sqlDB.SetMaxIdleConns(1)
	sqlDB.SetConnMaxLifetime(time.Hour)

	// 在自动迁移之前清理旧的CHECK约束
	if err := cleanupOldConstraints(); err != nil {
		return fmt.Errorf("failed to cleanup old constraints: %w", err)
	}

	// 自动迁移数据库结构
	if err := autoMigrate(); err != nil {
		return fmt.Errorf("failed to migrate database: %w", err)
	}

	if err := normalizeDailyDates(); err != nil {
		return fmt.Errorf("failed to normalize daily_domain_stats dates: %w", err)
	}
	if err := purgeSoftDeleted(); err != nil {
		return fmt.Errorf("failed to purge soft-deleted rows: %w", err)
	}

	log.Printf("Database initialized successfully at %s", dbPath)
	return nil
}

// autoMigrate 自动迁移数据库结构
func autoMigrate() error {
	// 升级前: domain_stats / daily_domain_stats 引入 (domain, path) 联合维度
	// 旧记录 path 为空, 无法拆分到具体 path; 直接清空旧聚合, 让新统计从零开始
	if err := migrateDomainStatsAddPath(); err != nil {
		return err
	}

	return DB.AutoMigrate(
		&model.APIEndpoint{},
		&model.DataSource{},
		&model.URLReplaceRule{},
		&model.Config{},
		&model.DomainStats{},
		&model.DailyDomainStats{},
		&model.BlockedDomain{},
		&model.Connection{},
	)
}

// normalizeDailyDates 把旧版写入的带时分秒的统计日期 (如 `2026-01-02 08:00:00+08:00`) 归并为 `YYYY-MM-DD`;
// 同一天的多行合并计数, 之后统计按文本日期比较
func normalizeDailyDates() error {
	return DB.Transaction(func(tx *gorm.DB) error {
		res := tx.Exec(`INSERT INTO daily_domain_stats (domain, path, date, count, created_at, updated_at)
			SELECT domain, path, date(date), SUM(count), MIN(created_at), MAX(updated_at)
			FROM daily_domain_stats
			WHERE length(date) > 10 AND deleted_at IS NULL AND date(date) IS NOT NULL
			GROUP BY domain, path, date(date)
			ON CONFLICT (domain, path, date) DO UPDATE SET count = count + excluded.count`)
		if res.Error != nil {
			return res.Error
		}
		if err := tx.Exec("DELETE FROM daily_domain_stats WHERE length(date) > 10").Error; err != nil {
			return err
		}
		if res.RowsAffected > 0 {
			log.Printf("已归并 %d 行旧格式的每日统计日期", res.RowsAffected)
		}
		return nil
	})
}

// purgeSoftDeleted 清掉旧版软删除留下的行; 现在一律硬删除, 残留行会占住唯一索引
func purgeSoftDeleted() error {
	for _, table := range []string{"api_endpoints", "data_sources", "url_replace_rules", "domain_stats", "daily_domain_stats", "blocked_domains"} {
		res := DB.Exec("DELETE FROM " + table + " WHERE deleted_at IS NOT NULL")
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected > 0 {
			log.Printf("已清理 %s 中 %d 行软删除数据", table, res.RowsAffected)
		}
	}
	return nil
}

// migrateDomainStatsAddPath 在引入 path 维度前清理旧的 domain 聚合表
// 旧数据按 domain 唯一, 加 path 列后无法回填具体路径, 保留会让总数翻倍
func migrateDomainStatsAddPath() error {
	for _, table := range []string{"domain_stats", "daily_domain_stats"} {
		var count int64
		if err := DB.Raw("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&count).Error; err != nil {
			return err
		}
		if count == 0 {
			continue
		}
		var hasPath int64
		// table 来自固定枚举, 不存在注入风险; pragma 不支持参数化表名
		if err := DB.Raw("SELECT COUNT(*) FROM pragma_table_info('" + table + "') WHERE name='path'").Scan(&hasPath).Error; err != nil {
			return err
		}
		if hasPath == 0 {
			log.Printf("迁移 %s: 引入 path 维度, 清空旧聚合数据", table)
			if err := DB.Exec("DELETE FROM " + table).Error; err != nil {
				return fmt.Errorf("清空 %s 失败: %w", table, err)
			}
		}
	}
	return nil
}

// cleanupOldConstraints 清理旧的CHECK约束
func cleanupOldConstraints() error {
	// 检查data_sources表是否存在且包含CHECK约束
	var count int64
	err := DB.Raw("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='data_sources'").Scan(&count).Error
	if err != nil {
		return err
	}

	// 如果表不存在，直接返回
	if count == 0 {
		log.Println("data_sources表不存在，跳过约束清理")
		return nil
	}

	// 检查是否有CHECK约束
	var constraintCount int64
	err = DB.Raw("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='data_sources' AND sql LIKE '%CHECK%'").Scan(&constraintCount).Error
	if err != nil {
		return err
	}

	// 如果没有CHECK约束，直接返回
	if constraintCount == 0 {
		log.Println("data_sources表没有CHECK约束，跳过清理")
		return nil
	}

	log.Println("检测到旧的CHECK约束，开始清理...")

	// 重建表，去掉CHECK约束
	// 1. 创建新表（不包含CHECK约束）
	createNewTableSQL := `
	CREATE TABLE data_sources_new (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		endpoint_id INTEGER NOT NULL,
		name TEXT NOT NULL,
		type TEXT NOT NULL,
		config TEXT NOT NULL,
		is_active BOOLEAN DEFAULT true,
		last_sync DATETIME,
		created_at DATETIME,
		updated_at DATETIME,
		deleted_at DATETIME
	)`

	if err := DB.Exec(createNewTableSQL).Error; err != nil {
		return fmt.Errorf("创建新表失败: %w", err)
	}

	// 2. 复制数据
	copyDataSQL := `
	INSERT INTO data_sources_new (id, endpoint_id, name, type, config, is_active, last_sync, created_at, updated_at, deleted_at)
	SELECT id, endpoint_id, name, type, config, is_active, last_sync, created_at, updated_at, deleted_at
	FROM data_sources`

	if err := DB.Exec(copyDataSQL).Error; err != nil {
		return fmt.Errorf("复制数据失败: %w", err)
	}

	// 3. 删除旧表
	if err := DB.Exec("DROP TABLE data_sources").Error; err != nil {
		return fmt.Errorf("删除旧表失败: %w", err)
	}

	// 4. 重命名新表
	if err := DB.Exec("ALTER TABLE data_sources_new RENAME TO data_sources").Error; err != nil {
		return fmt.Errorf("重命名表失败: %w", err)
	}

	log.Println("旧的CHECK约束清理完成")
	return nil
}

// Close 关闭数据库连接
func Close() error {
	if DB != nil {
		sqlDB, err := DB.DB()
		if err != nil {
			return err
		}
		return sqlDB.Close()
	}
	return nil
}

// GetConfig 获取配置值（带缓存）
func GetConfig(key string, defaultValue string) string {
	// 先检查缓存
	configCacheMutex.RLock()
	cached, exists := configCache[key]
	configCacheMutex.RUnlock()

	// 如果缓存存在且未过期，直接返回
	if exists && time.Since(cached.CachedAt) < cached.CacheTTL {
		if cached.Value == "" {
			return defaultValue
		}
		return cached.Value
	}

	// 从数据库查询; 不存在时缓存空值, 由调用方的默认值兜底
	var rows []model.Config
	if err := DB.Where("key = ?", key).Limit(1).Find(&rows).Error; err != nil {
		log.Printf("Failed to get config %s: %v", key, err)
		return defaultValue
	}
	value := ""
	if len(rows) > 0 {
		value = rows[0].Value
	}
	cacheConfig(key, value, 5*time.Minute)
	if value == "" {
		return defaultValue
	}
	return value
}

// cacheConfig 缓存配置值
func cacheConfig(key, value string, ttl time.Duration) {
	configCacheMutex.Lock()
	defer configCacheMutex.Unlock()

	configCache[key] = &CachedConfig{
		Value:    value,
		CachedAt: time.Now(),
		CacheTTL: ttl,
	}
}

// SetConfig 设置配置值
func SetConfig(key, value, configType string) error {
	var config model.Config
	err := DB.Where("key = ?", key).First(&config).Error

	if err == gorm.ErrRecordNotFound {
		// 创建新配置
		config = model.Config{
			Key:   key,
			Value: value,
			Type:  configType,
		}
		if err := DB.Create(&config).Error; err != nil {
			return err
		}
	} else if err != nil {
		return err
	} else {
		// 更新现有配置
		config.Value = value
		config.Type = configType
		if err := DB.Save(&config).Error; err != nil {
			return err
		}
	}

	// 清理缓存
	invalidateConfigCache(key)
	return nil
}

// invalidateConfigCache 清理指定配置的缓存
func invalidateConfigCache(key string) {
	configCacheMutex.Lock()
	defer configCacheMutex.Unlock()
	delete(configCache, key)
}

// ListConfigs 列出所有配置
func ListConfigs() ([]model.Config, error) {
	var configs []model.Config
	err := DB.Order("key").Find(&configs).Error
	return configs, err
}

// DeleteConfig 删除配置; 返回是否存在该键
func DeleteConfig(key string) (bool, error) {
	res := DB.Where("key = ?", key).Delete(&model.Config{})
	if res.Error != nil {
		return false, res.Error
	}
	invalidateConfigCache(key)
	return res.RowsAffected > 0, nil
}
