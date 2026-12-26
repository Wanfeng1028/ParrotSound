package cache

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"time"

	"parrot-backend-go/internal/config"

	"github.com/redis/go-redis/v9"
)

var ErrNotFound = errors.New("cache: key not found")

// Cache Redis 缓存封装，Redis only，无内存降级
type Cache struct {
	client *redis.Client
}

// New 创建 Redis 缓存客户端
func New(redisURL string) *Cache {
	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		opts = &redis.Options{Addr: config.RedisAddr(redisURL)}
	}
	client := redis.NewClient(opts)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		log.Printf("[WARN] Redis 连接失败: %v（缓存相关功能不可用）", err)
	} else {
		log.Println("Redis 连接成功")
	}

	return &Cache{client: client}
}

// Get 获取字符串值，key 不存在返回 ErrNotFound
func (c *Cache) Get(ctx context.Context, key string) (string, error) {
	val, err := c.client.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return "", ErrNotFound
	}
	return val, err
}

// Set 设置字符串值，带 TTL
func (c *Cache) Set(ctx context.Context, key, value string, ttl time.Duration) error {
	return c.client.Set(ctx, key, value, ttl).Err()
}

// Del 删除 key
func (c *Cache) Del(ctx context.Context, key string) error {
	return c.client.Del(ctx, key).Err()
}

// Incr 原子自增
func (c *Cache) Incr(ctx context.Context, key string) (int64, error) {
	return c.client.Incr(ctx, key).Result()
}

// DelByPrefix 按前缀删除（SCAN，避免 KEYS 阻塞）
func (c *Cache) DelByPrefix(ctx context.Context, prefix string) error {
	var cursor uint64
	for {
		keys, next, err := c.client.Scan(ctx, cursor, prefix+"*", 100).Result()
		if err != nil {
			return err
		}
		if len(keys) > 0 {
			if err := c.client.Del(ctx, keys...).Err(); err != nil {
				return err
			}
		}
		cursor = next
		if cursor == 0 {
			return nil
		}
	}
}

// Remember JSON 缓存：命中返回 true，未命中则执行 loader 并写入
func Remember[T any](ctx context.Context, c *Cache, key string, ttl time.Duration, loader func() (T, error)) (T, bool, error) {
	var zero T
	if c == nil {
		v, err := loader()
		return v, false, err
	}
	if raw, err := c.Get(ctx, key); err == nil {
		var cached T
		if json.Unmarshal([]byte(raw), &cached) == nil {
			return cached, true, nil
		}
	}
	v, err := loader()
	if err != nil {
		return zero, false, err
	}
	if data, err := json.Marshal(v); err == nil {
		_ = c.Set(ctx, key, string(data), ttl)
	}
	return v, false, nil
}

// Client 暴露原始客户端（供高级用法使用）
func (c *Cache) Client() *redis.Client {
	return c.client
}
