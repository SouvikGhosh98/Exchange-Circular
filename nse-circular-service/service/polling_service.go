package service

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
	"nse-circular-service/config"
	"nse-circular-service/models"
	"nse-circular-service/repository"
	"nse-circular-service/rss"

	"github.com/pgvector/pgvector-go"
	"github.com/robfig/cron/v3"
)

type PollingService struct {
	repo              repository.CircularRepository
	parser            *rss.Parser
	embeddingProvider EmbeddingProvider
	extractionService ExtractionService
	cron              *cron.Cron
	buffer            []models.Circular
	mu                sync.Mutex
}

func NewPollingService(repo repository.CircularRepository, parser *rss.Parser, embedProvider EmbeddingProvider, extractionSvc ExtractionService) *PollingService {
	appConfig := config.Application()
	return &PollingService{
		repo:              repo,
		parser:            parser,
		embeddingProvider: embedProvider,
		extractionService: extractionSvc,
		buffer:            make([]models.Circular, 0, appConfig.BufferLength),
	}
}

func (s *PollingService) Start() {
	s.cron = cron.New()

	// 1. Run immediately on startup
	log.Println("Performing initial poll...")
	s.Poll()

	// 2. Schedule to run every hour
	_, err := s.cron.AddFunc("@hourly", func() {
		s.Poll()
	})
	if err != nil {
		log.Fatalf("Error scheduling cron job: %v", err)
	}

	s.cron.Start()
	log.Println("Cron scheduler started. Polling every hour.")

	// Keep the service running until interrupted
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down Polling Service...")
	s.cron.Stop()

	// Final flush on signal shutdown
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	s.flush(shutdownCtx)

	log.Println("Polling Service exited.")
}

func (s *PollingService) Poll() {
	pollCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	circulars, err := s.parser.FetchCirculars(pollCtx)
	if err != nil {
		log.Printf("Error polling RSS feed: %v", err)
		return
	}

	for _, circ := range circulars {
		s.addToBuffer(pollCtx, circ)
	}

	// Always flush remaining items natively when loop resolves
	err = s.flush(pollCtx)
	if err != nil {
		log.Printf("Error flushing remaining buffer items: %v", err)
	}
}

func (s *PollingService) addToBuffer(ctx context.Context, circular models.Circular) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.buffer = append(s.buffer, circular)

	if len(s.buffer) >= cap(s.buffer) {
		err := s.flushLocked(ctx)
		if err != nil {
			log.Printf("Failed to flush buffer: %v", err)
		}
	}
}

func (s *PollingService) flush(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.flushLocked(ctx)
}

func (s *PollingService) flushLocked(ctx context.Context) error {
	if len(s.buffer) == 0 {
		return nil
	}

	// 1. Save circulars to metadata table
	err := s.repo.SaveBatch(ctx, s.buffer)
	if err != nil {
		log.Printf("Failed to batch save circulars: %v", err)
		return err
	}

	log.Printf("Successfully dumped %d circulars to the database.", len(s.buffer))
	// 2. Generate and save embeddings
	go s.generateAndSaveEmbeddings(context.Background(), s.buffer)

	// Reset slice preserving capacity
	s.buffer = s.buffer[:0]
	return nil
}

func (s *PollingService) generateAndSaveEmbeddings(ctx context.Context, circulars []models.Circular) {
	if s.embeddingProvider == nil {
		return
	}

	log.Printf("Processing embeddings and extraction for %d circulars...", len(circulars))
	for _, c := range circulars {
		if c.ID == 0 {
			// Skip if ID wasn't assigned (e.g. record already existed)
			continue
		}

		fullContent := c.Content
		if fullContent == "" {
			var err error
			fullContent, err = rss.FetchFullContent(ctx, c.Link)
			if err != nil {
				log.Printf("Warning: Failed to fetch full content for %s: %v", c.Link, err)
				fullContent = c.Description
			} else {
				// Save content back to database for persistence
				updateErr := s.repo.UpdateContent(ctx, c.ID, fullContent)
				if updateErr != nil {
					log.Printf("Warning: Failed to save content for circular %d: %v", c.ID, updateErr)
				}
			}
		}

		// Prepend title and description to the first chunk for better retrieval context
		header := fmt.Sprintf("Title: %s\nSummary: %s\n", c.Title, c.Description)
		allContent := header + fullContent

		// Split content into chunks using config values
		appConfig := config.Application()
		chunks := ChunkText(allContent, appConfig.ChunkSize, appConfig.ChunkOverlap)
		if len(chunks) == 0 {
			continue
		}

				log.Printf("Generating %d chunk embeddings for circular ID %d", len(chunks), c.ID)
		vectors, err := s.embeddingProvider.GenerateEmbeddings(ctx, chunks)
		if err != nil {
			log.Printf("Error generating embeddings for circular %d: %v", c.ID, err)
			continue
		}

		embeddings := make([]models.Embedding, 0, len(vectors))
		for i, v := range vectors {
			embeddings = append(embeddings, models.Embedding{
				CircularID: c.ID,
				Embedding:  pgvector.NewVector(v),
				Content:    chunks[i],
				Metadata:   "{}",
				CreatedAt:  time.Now(),
			})
		}

		if len(embeddings) > 0 {
			err = s.repo.SaveEmbeddings(ctx, embeddings)
			if err != nil {
				log.Printf("Error saving %d embeddings for circular %d: %v", len(embeddings), c.ID, err)
			}
		}

		// 3. Trigger structured data extraction
		if s.extractionService != nil {
			go func(circ models.Circular) {
				_, err := s.extractionService.ExtractStructuredData(ctx, circ)
				if err != nil {
					log.Printf("Error extracting structured data for circular %d: %v", circ.ID, err)
				}
			}(c)
		}
	}
}
