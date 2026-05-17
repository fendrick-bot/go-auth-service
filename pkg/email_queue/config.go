package emailqueue

import "time"

type Config struct {
	RedisAddr      string
	QueueKey       string
	FailureKey     string
	RedisTimeout   time.Duration
	MaxRetries     int
	InitialBackoff time.Duration
	MaxBackoff     time.Duration
	WorkerCount    int
}
