package repository

import (
	"context"

	"nse-circular-service/client/database"
	"nse-circular-service/models"

	"gorm.io/gorm/clause"
)

type CircularRepository interface {
	SaveBatch(ctx context.Context, circulars []models.Circular) error
	SaveEmbeddings(ctx context.Context, embeddings []models.Embedding) error
	SaveStructuredData(ctx context.Context, data models.StructuredCircularData) error
	SaveIsinChange(ctx context.Context, change models.IsinChange) error
	UpdateContent(ctx context.Context, id uint, content string) error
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

	db := database.WithContext(ctx, database.NseCircularDatabase)

	// Upsert: Do nothing on conflict (since link is unique constraints in DB)
	return db.
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(&circulars).Error
}

func (r *circularRepositoryImpl) SaveEmbeddings(ctx context.Context, embeddings []models.Embedding) error {
	if len(embeddings) == 0 {
		return nil
	}

	db := database.WithContext(ctx, database.NseCircularDatabase)
	return db.Create(&embeddings).Error
}

func (r *circularRepositoryImpl) SaveStructuredData(ctx context.Context, data models.StructuredCircularData) error {
	db := database.WithContext(ctx, database.NseCircularDatabase)
	return db.Create(&data).Error
}

func (r *circularRepositoryImpl) SaveIsinChange(ctx context.Context, change models.IsinChange) error {
	db := database.WithContext(ctx, database.NseCircularDatabase)
	return db.Create(&change).Error
}

func (r *circularRepositoryImpl) UpdateContent(ctx context.Context, id uint, content string) error {
	db := database.WithContext(ctx, database.NseCircularDatabase)
	return db.Model(&models.Circular{}).Where("id = ?", id).Update("content", content).Error
}


