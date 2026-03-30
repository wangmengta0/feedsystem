package redis

import "github.com/redis/go-redis/v9"

var RdbReplay *redis.Client

func InitRedis() {
	RdbReplay = redis.NewClient(&redis.Options{
		Addr:     "redis:6379",
		Password: "123456",
		DB:       0,
	})
}
