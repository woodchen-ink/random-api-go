package service

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"os"
	"strconv"
	"sync"
	"time"

	"random-api-go/database"
)

// URLCache 列表型数据源 (兰空 / S3 / 手动) 的 URL 缓存。
//
//   - 内存缓存永久有效, 只在数据源变更、手动同步或定期刷新时更新
//   - 同一数据源的拉取串行执行 (每个数据源一把锁), 后发起的强制刷新一定在旧拉取之后落盘
//   - 每次成功拉取后整份写入 `<data_dir>/url-cache.json`, 启动时按配置摘要恢复 (配置没变才用), 重启无需重新拉取
type URLCache struct {
	diskPath string

	mu      sync.RWMutex
	entries map[uint]cacheEntry

	gateMu sync.Mutex
	gates  map[uint]*sync.Mutex

	warmMu  sync.Mutex
	warming map[uint]bool

	diskMu sync.Mutex

	progress *syncTracker
}

type cacheEntry struct {
	configHash string
	urls       []string
}

// diskEntry 落盘格式, 与 Rust 版共用同一文件
type diskEntry struct {
	ConfigHash string   `json:"config_hash"`
	URLs       []string `json:"urls"`
}

// SourceRef 加载数据源所需的最小信息
type SourceRef struct {
	ID     uint
	Type   string
	Config string
}

// ConfigHash 数据源配置摘要; 配置变了旧列表就不再可用
func ConfigHash(config string) string {
	sum := sha256.Sum256([]byte(config))
	return hex.EncodeToString(sum[:12])
}

func NewURLCache(diskPath string) *URLCache {
	return &URLCache{
		diskPath: diskPath,
		entries:  make(map[uint]cacheEntry),
		gates:    make(map[uint]*sync.Mutex),
		warming:  make(map[uint]bool),
		progress: newSyncTracker(),
	}
}

// Get 取已缓存的列表; 返回的切片只读
func (c *URLCache) Get(id uint) ([]string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	e, ok := c.entries[id]
	return e.urls, ok
}

// Len 已缓存的 URL 数; 未缓存返回 nil
func (c *URLCache) Len(id uint) *int {
	if urls, ok := c.Get(id); ok {
		n := len(urls)
		return &n
	}
	return nil
}

func (c *URLCache) Invalidate(id uint) {
	c.mu.Lock()
	delete(c.entries, id)
	c.mu.Unlock()
}

// Forget 数据源删除后清掉其缓存与同步进度
func (c *URLCache) Forget(id uint) {
	c.Invalidate(id)
	c.progress.forget(id)
}

// Progress 各数据源最近一次拉取的进度 (含正在进行的)
func (c *URLCache) Progress() []SyncProgress {
	return c.progress.snapshot()
}

// Syncing 数据源是否正在拉取
func (c *URLCache) Syncing(id uint) bool {
	return c.progress.running(id)
}

// Stats 缓存条目数与 URL 总数
func (c *URLCache) Stats() (sources, urls int) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	for _, e := range c.entries {
		urls += len(e.urls)
	}
	return len(c.entries), urls
}

// Restore 启动时从磁盘恢复; 只恢复配置摘要与当前配置一致的条目
func (c *URLCache) Restore(sources []SourceRef) int {
	data, err := os.ReadFile(c.diskPath)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			log.Printf("读取 URL 缓存文件失败: %v", err)
		}
		return 0
	}
	var disk map[string]diskEntry
	if err := json.Unmarshal(data, &disk); err != nil {
		log.Printf("URL 缓存文件损坏, 已忽略: %v", err)
		return 0
	}
	restored := 0
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, s := range sources {
		d, ok := disk[strconv.FormatUint(uint64(s.ID), 10)]
		if !ok || len(d.URLs) == 0 || d.ConfigHash != ConfigHash(s.Config) {
			continue
		}
		c.entries[s.ID] = cacheEntry{configHash: d.ConfigHash, urls: d.URLs}
		restored++
	}
	return restored
}

// Load 取列表; 未缓存或 force 时拉取并等待结果
func (c *URLCache) Load(s SourceRef, force bool) ([]string, error) {
	if !force {
		if urls, ok := c.Get(s.ID); ok {
			return urls, nil
		}
	}
	gate := c.gate(s.ID)
	gate.Lock()
	defer gate.Unlock()
	// 普通读取: 排队期间可能已被其它请求填好, 直接复用。
	// 强制刷新不复用: 排队中完成的那次可能用的是修改前的配置
	if !force {
		if urls, ok := c.Get(s.ID); ok {
			return urls, nil
		}
	}

	started := time.Now()
	rep := c.progress.start(s.ID)
	urls, err := fetchList(s.Type, s.Config, rep)
	rep.finish(len(urls), err)
	if err != nil {
		return nil, err
	}
	log.Printf("数据源 %d (%s) 拉取完成: %d 个 URL, 耗时 %v", s.ID, s.Type, len(urls), time.Since(started).Round(time.Millisecond))
	if len(urls) == 0 {
		return urls, nil
	}
	c.mu.Lock()
	c.entries[s.ID] = cacheEntry{configHash: ConfigHash(s.Config), urls: urls}
	c.mu.Unlock()
	c.persist()
	if err := database.DB.Exec("UPDATE data_sources SET last_sync = ? WHERE id = ?", time.Now(), s.ID).Error; err != nil {
		log.Printf("更新数据源 %d 同步时间失败: %v", s.ID, err)
	}
	return urls, nil
}

// Warm 后台加载未缓存的数据源, 不等待结果; 同一数据源同时只预热一次
func (c *URLCache) Warm(s SourceRef) {
	if _, ok := c.Get(s.ID); ok {
		return
	}
	c.warmMu.Lock()
	if c.warming[s.ID] {
		c.warmMu.Unlock()
		return
	}
	c.warming[s.ID] = true
	c.warmMu.Unlock()

	go func() {
		defer func() {
			c.warmMu.Lock()
			delete(c.warming, s.ID)
			c.warmMu.Unlock()
		}()
		if _, err := c.Load(s, false); err != nil {
			log.Printf("预热数据源 %d 失败: %v", s.ID, err)
		}
	}()
}

// Refresh 后台强制重新拉取 (保存后预热用), 不阻塞调用方
func (c *URLCache) Refresh(s SourceRef) {
	go func() {
		if _, err := c.Load(s, true); err != nil {
			log.Printf("预加载数据源 %d 失败: %v", s.ID, err)
		}
	}()
}

// rehash 数据源 config 文本变了但实际内容不变 (如改为引用对接配置) 时, 按新配置更新摘要并落盘
func (c *URLCache) rehash(sources []SourceRef) {
	changed := false
	c.mu.Lock()
	for _, s := range sources {
		if e, ok := c.entries[s.ID]; ok {
			if h := ConfigHash(s.Config); h != e.configHash {
				e.configHash = h
				c.entries[s.ID] = e
				changed = true
			}
		}
	}
	c.mu.Unlock()
	if changed {
		c.persist()
	}
}

func (c *URLCache) gate(id uint) *sync.Mutex {
	c.gateMu.Lock()
	defer c.gateMu.Unlock()
	g, ok := c.gates[id]
	if !ok {
		g = &sync.Mutex{}
		c.gates[id] = g
	}
	return g
}

// persist 整份缓存写盘 (临时文件 + 改名); 失败只记日志
func (c *URLCache) persist() {
	c.diskMu.Lock()
	defer c.diskMu.Unlock()

	c.mu.RLock()
	snapshot := make(map[string]diskEntry, len(c.entries))
	for id, e := range c.entries {
		snapshot[strconv.FormatUint(uint64(id), 10)] = diskEntry{ConfigHash: e.configHash, URLs: e.urls}
	}
	c.mu.RUnlock()

	data, err := json.Marshal(snapshot)
	if err != nil {
		log.Printf("编码 URL 缓存失败: %v", err)
		return
	}
	tmp := c.diskPath + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		log.Printf("写入 URL 缓存文件失败: %v", err)
		return
	}
	if err := os.Rename(tmp, c.diskPath); err != nil {
		log.Printf("替换 URL 缓存文件失败: %v", err)
	}
}
