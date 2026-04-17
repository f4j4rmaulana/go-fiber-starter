package redis

import (
	"context"
	"fmt"
	"log"

	goredis "github.com/redis/go-redis/v9"
	"go-fiber-starter/config"
)

var Client *goredis.Client

// Connect initialises the Redis client. Only runs if ENABLE_REDIS=true.
func Connect() {
	if !config.App.EnableRedis {
		log.Println("[redis] disabled, skipping connection")
		return
	}

	addr := fmt.Sprintf("%s:%s", config.App.RedisHost, config.App.RedisPort)
	Client = goredis.NewClient(&goredis.Options{
		Addr: addr,
	})

	if err := Client.Ping(context.Background()).Err(); err != nil {
		log.Fatalf("[redis] failed to connect: %v", err)
	}
	log.Println("[redis] connected successfully to", addr)
}
