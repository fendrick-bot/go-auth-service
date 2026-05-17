package emailqueue

import (
	"context"
	"encoding/json"
	"log"

	"github.com/redis/go-redis/v9"
)

var (
	redisClient *redis.Client
	cfg         Config
)

func InitRedis(c Config) (*redis.Client, error) {
	cfg = c
	redisClient = redis.NewClient(&redis.Options{
		Addr: cfg.RedisAddr,
	})
	log.Println("✅ Email Queue initialized: ", cfg.RedisAddr)
	err := redisClient.Ping(context.Background()).Err()
	return redisClient, err
}
func EnqueueEmail(job EmailJob) error {
	job.Retries = 0
	jobJSON, err := json.Marshal(job)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), cfg.RedisTimeout)
	defer cancel()

	err = redisClient.LPush(ctx, cfg.QueueKey, jobJSON).Err()
	if err != nil {
		return err
	}
	log.Printf("✅ Enqued email! reciever : %s", job.To)
	return nil
}

func CloseRedis() {
	if err := redisClient.Close(); err != nil {
		log.Printf("Error closing Redis client: %v", err)
	} else {
		log.Println("✅ Redis client closed successfully")
	}
}
