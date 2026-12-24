package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/kemblesong/forecasts/internal/config"
	"github.com/kemblesong/forecasts/internal/db"
	"github.com/kemblesong/forecasts/internal/repository"
	"github.com/kemblesong/forecasts/internal/service"
)

func main() {
	log.Println("Starting pulse worker...")

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Validate required API keys
	if cfg.OpenAIAPIKey == "" {
		log.Fatal("OPENAI_API_KEY is required")
	}
	if cfg.TavilyAPIKey == "" {
		log.Fatal("TAVILY_API_KEY is required")
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		sig := <-sigChan
		log.Printf("Received signal %v, shutting down...", sig)
		cancel()
	}()

	pool, err := db.NewPool(ctx)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer pool.Close()

	queries := repository.New(pool)
	pulseService := service.NewPulseService(queries, cfg.OpenAIAPIKey, cfg.OpenAIModel, cfg.TavilyAPIKey)

	log.Printf("Pulse worker started with interval: %v, model: %s", cfg.PulseInterval, cfg.OpenAIModel)

	// Run immediately on startup
	processQuestionsDueForUpdate(ctx, queries, pulseService)

	// Then run on ticker
	ticker := time.NewTicker(cfg.PulseInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("Worker shutting down...")
			return
		case <-ticker.C:
			processQuestionsDueForUpdate(ctx, queries, pulseService)
		}
	}
}

func processQuestionsDueForUpdate(ctx context.Context, queries *repository.Queries, pulseService *service.PulseService) {
	log.Println("Checking for questions due for update...")

	questions, err := queries.ListQuestionsDueForUpdate(ctx)
	if err != nil {
		log.Printf("Failed to list questions due for update: %v", err)
		return
	}

	if len(questions) == 0 {
		log.Println("No questions due for update")
		return
	}

	log.Printf("Found %d questions due for update", len(questions))

	for _, question := range questions {
		select {
		case <-ctx.Done():
			return
		default:
		}

		if err := pulseService.ProcessQuestion(ctx, question); err != nil {
			log.Printf("Failed to process question %s: %v", question.ID.Bytes, err)
			continue
		}

		// Small delay between questions to avoid rate limits
		time.Sleep(2 * time.Second)
	}

	log.Println("Pulse update cycle complete")
}
