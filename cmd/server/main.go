package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"text/template"
	"time"

	"github.com/fendrick-bot/go-auth-service/internal/config"
	"github.com/fendrick-bot/go-auth-service/internal/routes"
	emailqueue "github.com/fendrick-bot/go-auth-service/pkg/email_queue"
	"github.com/gin-gonic/gin"
)

func main() {
	config.LoadConfig()
	db := config.ConnectDB()

	// Setup context with cancellation for graceful shutdown
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Setup email delivery worker
	cfg := emailqueue.Config{
		RedisAddr:      "localhost:6379",
		QueueKey:       "email:jobs",
		FailureKey:     "email:failed",
		RedisTimeout:   5 * time.Second,
		MaxRetries:     3,
		InitialBackoff: 1 * time.Second,
		MaxBackoff:     30 * time.Second,
		WorkerCount:    5,
	}

	redisClient, err := emailqueue.InitRedis(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize Redis: %v", err)
	}
	defer emailqueue.CloseRedis()

	// Start email workers
	wg := emailqueue.StartEmailWorker(ctx)

	go func() {
		<-ctx.Done()
		log.Println("Shutting down...")
		stop()    // Cancel context to stop workers
		wg.Wait() // Wait for workers to finish
		if err := db.Close(); err != nil {
			log.Printf("Error closing DB: %v", err)
		}
		log.Println("✅ Service stopped cleanly")
		os.Exit(0)
	}()

	// Start HTTP server
	r := gin.Default()
	r.SetFuncMap(template.FuncMap{})
	r.LoadHTMLGlob("internal/templates/page_templates/*")

	routes.PageRoutes(r)
	routes.AuthRoutes(r, db, redisClient)

	if err := r.Run(":" + config.AuthConfig.Port); err != nil {
		log.Printf("Server error: %v", err)
	}
}
