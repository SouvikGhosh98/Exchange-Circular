package service

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"nse-circular-service/repository"
	"nse-circular-service/rss"

	"github.com/robfig/cron/v3"
)

type PollingService struct {
	buffer *repository.CircularBuffer
	parser *rss.Parser
	cron   *cron.Cron
}

func NewPollingService(buffer *repository.CircularBuffer, parser *rss.Parser) *PollingService {
	return &PollingService{
		buffer: buffer,
		parser: parser,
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
	s.buffer.Flush(shutdownCtx)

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
		err := s.buffer.Add(pollCtx, circ)
		if err != nil {
			log.Printf("Failed to add circular to buffer: %v", err)
		}
	}

	// Always flush remaining items natively when loop resolves
	err = s.buffer.Flush(pollCtx)
	if err != nil {
		log.Printf("Error flushing remaining buffer items: %v", err)
	}
}
