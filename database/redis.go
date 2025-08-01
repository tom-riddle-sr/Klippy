// 檔案路徑: database/redis.go
package database

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/redis/go-redis/v9"
)

var Ctx = context.Background()

func NewRedisClient() *redis.Client {
	redisAddr := os.Getenv("REDIS_ADDR")
	fmt.Println("Redis 地址:", redisAddr)
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}

	db := redis.NewClient(&redis.Options{
		Addr:     redisAddr,
		Password: "", // no password set
		DB:       0,  // use default DB
	})

	// 測試連線
	_, err := db.Ping(Ctx).Result()
	if err != nil {
		log.Fatalf("無法連接到 Redis: %v", err)
	}

	log.Println("成功連接到 Redis！")
	return db
}
