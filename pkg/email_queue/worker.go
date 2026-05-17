package emailqueue

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"sync"
	"time"

	"github.com/fendrick-bot/go-auth-service/internal/utils"
	"github.com/redis/go-redis/v9"
)

func StartEmailWorker(ctx context.Context) *sync.WaitGroup {
	var wg sync.WaitGroup
	for i := range cfg.WorkerCount {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			log.Printf("✅ worker %d started", id)
			for {
				select {
				case <-ctx.Done():
					log.Printf("⚠️ worker %d shutting down", id)
					return
				default:
					popAndProcess()
				}
			}
		}(i)
	}
	return &wg
}
func popAndProcess() {
	ctx, cancel := context.WithTimeout(context.Background(), cfg.RedisTimeout)
	defer cancel()

	res, err := redisClient.BLPop(ctx, cfg.RedisTimeout, cfg.QueueKey).Result()

	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			return
		}
		if !errors.Is(err, redis.Nil) {
			log.Printf("Redis BLPop error : %v", err)
		}
		return
	}

	var job EmailJob
	err = json.Unmarshal([]byte(res[1]), &job)
	if err != nil {
		log.Printf("⚠️ Failed to unmarshal email: %v", err)
	}

	err = processWithRetry(job)
	if err != nil {
		log.Printf("Giving up on job to %s : %v", job.To, err)
		deadLetter(job)
	}
}
func processWithRetry(job EmailJob) error {
	nor := job.Retries
	for nor <= cfg.MaxRetries {
		err := utils.SendEmail(context.Background(), job.Type, job.RecieverName, job.To, job.Token)

		if err == nil {
			return nil
		}
		backoff := time.Duration(math.Min(float64(cfg.InitialBackoff)*math.Pow(2, float64(nor)), float64(cfg.MaxBackoff)))

		time.Sleep(backoff)
		nor++
	}
	return fmt.Errorf("max retries reached")
}
func deadLetter(job EmailJob) {
	data, _ := json.Marshal(job)
	ctx, cancel := context.WithTimeout(context.Background(), cfg.RedisTimeout)
	defer cancel()
	redisClient.RPush(ctx, cfg.FailureKey, data)
}
