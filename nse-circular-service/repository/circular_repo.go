package repository

import (
	"context"
	"log"
	"sync"

	"nse-circular-service/client/database"
	"nse-circular-service/models"

	"gorm.io/gorm/clause"
)

type CircularRepository interface {
	SaveBatch(ctx context.Context, circulars []models.Circular) error
}

type circularRepositoryImpl struct {
}

func NewCircularRepository() CircularRepository {
	return &circularRepositoryImpl{}
}

func (r *circularRepositoryImpl) SaveBatch(ctx context.Context, circulars []models.Circular) error {
	if len(circulars) == 0 {
		return nil
	}

	db:= database.WithContext(ctx, database.NseCircularDatabase)

	// Upsert: Do nothing on conflict (since link is unique constraints in DB)
	return db.
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(&circulars).Error
}

type CircularBuffer struct {
	repo       CircularRepository
	buffer     []models.Circular
	maxLength  int
	mu         sync.Mutex
}

func NewCircularBuffer(repo CircularRepository, maxLength int) *CircularBuffer {
	return &CircularBuffer{
		repo:      repo,
		buffer:    make([]models.Circular, 0, maxLength),
		maxLength: maxLength,
	}
}

func (b *CircularBuffer) Add(ctx context.Context, circular models.Circular) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.buffer = append(b.buffer, circular)

	if len(b.buffer) >= b.maxLength {
		return b.flushLocked(ctx)
	}
	return nil
}

func (b *CircularBuffer) Flush(ctx context.Context) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.flushLocked(ctx)
}

func (b *CircularBuffer) flushLocked(ctx context.Context) error {
	if len(b.buffer) == 0 {
		return nil
	}

	err := b.repo.SaveBatch(ctx, b.buffer)
	if err != nil {
		log.Printf("Failed to batch save circulars: %v", err)
		return err
	}

	log.Printf("Successfully dumped %d circulars to the database.", len(b.buffer))
	
	// Reset slice preserving capacity
	b.buffer = b.buffer[:0]
	return nil
}
