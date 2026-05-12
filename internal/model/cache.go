package model

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

// contentHash 对内容做 MD5 哈希，作为缓存键
func contentHash(content string) string {
	sum := md5.Sum([]byte(content))
	return hex.EncodeToString(sum[:])
}

// cacheKey 生成 Redis 缓存键：audit:cache:<md5>
func cacheKey(content string) string {
	return fmt.Sprintf("audit:cache:%s", contentHash(content))
}

// CachedReviewer 带缓存的审核器装饰器，实现 Reviewer 接口
type CachedReviewer struct {
	reviewer Reviewer
	rdb      *redis.Client
	ttl      time.Duration
	sf       *singleflight
}

// singleflight 合并同一内容的并发请求，只调一次底层 API
type singleflight struct {
	mu    sync.Mutex
	calls map[string]*call
}

type call struct {
	wg  sync.WaitGroup
	val AuditResult
	err error
}

func newSingleflight() *singleflight {
	return &singleflight{calls: make(map[string]*call)}
}

func (s *singleflight) Do(key string, fn func() (AuditResult, error)) (AuditResult, error) {
	s.mu.Lock()
	if c, ok := s.calls[key]; ok {
		s.mu.Unlock()
		c.wg.Wait() // 等其他 goroutine 完成
		return c.val, c.err
	}
	c := &call{}
	c.wg.Add(1)
	s.calls[key] = c
	s.mu.Unlock()

	c.val, c.err = fn()
	c.wg.Done()

	s.mu.Lock()
	delete(s.calls, key)
	s.mu.Unlock()

	return c.val, c.err
}

// NewCachedReviewer 创建一个带缓存 + singleflight 的审核器
// reviewer: 底层审核器（TextReviewer 或 ImageReviewer）
// rdb: Redis 客户端
// ttl: 缓存过期时间
func NewCachedReviewer(reviewer Reviewer, rdb *redis.Client, ttl time.Duration) *CachedReviewer {
	return &CachedReviewer{
		reviewer: reviewer,
		rdb:      rdb,
		ttl:      ttl,
		sf:       newSingleflight(),
	}
}

// Review 先查缓存 → 缓存未命中则 singleflight 调底层审核 → 写缓存
func (c *CachedReviewer) Review(ctx context.Context, task Task) (AuditResult, error) {
	key := cacheKey(task.Content)

	// 1. 查 Redis 缓存
	cached, err := c.rdb.Get(ctx, key).Result()
	if err == nil {
		var result AuditResult
		if json.Unmarshal([]byte(cached), &result) == nil {
			return result, nil
		}
	}

	// 2. 缓存未命中 → singleflight 防击穿
	return c.sf.Do(key, func() (AuditResult, error) {
		// 再查一次缓存（可能其他 goroutine 已写入）
		cached2, err := c.rdb.Get(ctx, key).Result()
		if err == nil {
			var result AuditResult
			if json.Unmarshal([]byte(cached2), &result) == nil {
				return result, nil
			}
		}

		// 3. 调底层 Reviewer
		result, err := c.reviewer.Review(ctx, task)
		if err != nil {
			return AuditResult{}, err
		}

		// 4. 写入缓存
		data, _ := json.Marshal(result)
		c.rdb.Set(ctx, key, data, c.ttl)

		return result, nil
	})
}
