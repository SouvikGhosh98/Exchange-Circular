package main

import (
	"context"
	"log"

	"nse-circular-service/client/database"
	"nse-circular-service/config"
	"nse-circular-service/repository"
	"nse-circular-service/rss"
	"nse-circular-service/service"
)

func main() {
	ctx := context.Background()
	log.Println("Starting NSE Circular RSS Poller...")

	// 1. Initialize Configuration
	config.Init(ctx)

	// 2. Initialize Database Client
	database.Init(ctx)

	// 3. Setup repository and buffer instance
	repo := repository.NewCircularRepository()
	
	parser := rss.NewParser()
	embedProvider := service.NewOllamaEmbeddingProvider()
	extractionSvc := service.NewExtractionService(repo)
	pollingSvc := service.NewPollingService(repo, parser, embedProvider, extractionSvc)
	
	// 4. Start the service
	pollingSvc.Start()
}
