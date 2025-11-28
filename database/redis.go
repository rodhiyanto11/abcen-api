package database

import (
	"context"
	"fmt"
	"github.com/go-redis/redis/v8"
	"log"
	"os"
	"strconv"
	"time"
)

type RedisDB struct {
	Client *redis.Client
}

func NewRedisDB() *RedisDB {

	addr := os.Getenv("REDIS_HOST")
	user := os.Getenv("REDIS_USERNAME")
	pass := os.Getenv("REDIS_PASSWORD")
	dbin := os.Getenv("REDIS_DB")

	finalDb, err := strconv.ParseInt(dbin, 10, 8)
	if err != nil {
		log.Print("Error Parse redis env")
		return nil
	}
	if addr == "" {
		addr = "localhost:6379" // default fallback
	}

	conf := &redis.Options{
		Addr:     addr,
		Username: user,
		Password: pass,
		DB:       int(finalDb),
		//ReadTimeout:  30 * time.Second,
		//WriteTimeout: 30 * time.Second,
	}
	client := redis.NewClient(conf)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		fmt.Println("⚠️  Warning: Failed to connect to Redis:", err)
	}
	return &RedisDB{
		Client: client,
	}
}
func (r *RedisDB) Set(ctx context.Context, key string, value string, ttl time.Duration) error {
	return r.Client.Set(ctx, key, value, ttl).Err()
}

func (r *RedisDB) Get(ctx context.Context, key string) (string, error) {
	return r.Client.Get(ctx, key).Result()
}

func (r *RedisDB) Delete(ctx context.Context, key string) error {
	return r.Client.Del(ctx, key).Err()
}
