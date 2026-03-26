package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rs/zerolog/log"

	"nse-circular-service/config"
	"nse-circular-service/config/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

var dbMap = make(map[string]*gorm.DB)

const (
	NseCircularDatabase = "nse_circular"
)

func Init(ctx context.Context) {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-quit
		log.Warn().Msg("receive interrupt signal in Database")
		closeErr := Close()
		if closeErr != nil {
			log.Error().Err(closeErr).Msg("error closing the database")
		}
		log.Info().Msg("Database Closed")
	}()

	// Initialize NSE Circular database
	dbConfig := config.Database()
	err := initDatabase(ctx, NseCircularDatabase, &dbConfig)
	if err != nil {
		log.Fatal().Err(err).Msg("error initializing nse_circular database")
	}
}

func initDatabase(ctx context.Context, name string, dbConfig *models.DatabaseConfig) error {
	var db *gorm.DB
	var sqlDB *sql.DB
	var err error

	dialector := postgres.Open(dbConfig.URL)

	db, err = gorm.Open(dialector, &gorm.Config{
		NamingStrategy: schema.NamingStrategy{
			SingularTable: true,
		},
		PrepareStmt: true,
		Logger:      logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return err
	}

	// creating the SQL DB Handler
	sqlDB, err = db.DB()
	if err != nil {
		return err
	}

	err = sqlDB.Ping()
	if err != nil {
		return err
	}

	// now set the configurations
	sqlDB.SetMaxOpenConns(dbConfig.MaxOpenConns)
	sqlDB.SetMaxIdleConns(dbConfig.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(time.Second * time.Duration(dbConfig.ConnMaxLifetime))

	dbMap[name] = db
	log.Info().Str("name", name).Msg("database initialised")
	return nil
}

// Get returns the gorm handler.
func Get(name string) *gorm.DB {
	return dbMap[name]
}

// WithContext returns the gorm handler with proper deadline.
func WithContext(ctx context.Context, name string) *gorm.DB {
	if db, ok := dbMap[name]; ok {
		return db.WithContext(ctx)
	}
	return nil
}

// WithinTransaction executes a function within a database transaction.
func WithinTransaction(ctx context.Context, name string, fn func(tx *gorm.DB) error) (err error) {
	db := Get(name)
	if db == nil {
		return fmt.Errorf("database %s not initialized", name)
	}

	return db.Transaction(func(tx *gorm.DB) error {
		return fn(tx)
	})
}

// Close to close the connection.
func Close() (err error) {
	for name, db := range dbMap {
		if sqlDB, dbError := db.DB(); dbError == nil {
			err = sqlDB.Close()
			if err != nil {
				log.Error().Err(err).Str("database", name).Msg("failed to close database")
			}
		}
	}
	return err
}

type QueryConfig struct {
	Timeout                 time.Duration
	Retries                 int
	RetryDelayInMilliSecond time.Duration
}

func ExecuteWithRetry(ctx context.Context, db *gorm.DB, queryFunc func(tx *gorm.DB) error, config QueryConfig) error {
	var err error

	for attempt := 1; attempt <= config.Retries; attempt++ {
		timeoutContext, cancel := context.WithTimeout(ctx, config.Timeout)
		
		tx := db.WithContext(timeoutContext)
		err = queryFunc(tx)
		cancel()

		if err == nil {
			return nil
		}

		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			log.Error().Msg(fmt.Sprintf("Attempt %d/%d timed out", attempt, config.Retries))
		} else {
			log.Error().Err(err).Msg(fmt.Sprintf("Attempt %d/%d failed", attempt, config.Retries))
		}
		
		if attempt < config.Retries {
			time.Sleep(config.RetryDelayInMilliSecond)
		}
	}

	return fmt.Errorf("query failed after %d attempts: %w", config.Retries, err)
}