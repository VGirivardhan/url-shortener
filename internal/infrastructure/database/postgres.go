package database

import (
	"fmt"
	"time"

	"url-shortener/internal/config"
	"url-shortener/internal/infrastructure/database/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// NewPostgresDB creates a new PostgreSQL database connection using GORM
func NewPostgresDB(cfg config.DatabaseConfig) (*gorm.DB, error) {
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s TimeZone=UTC",
		cfg.Host, cfg.Port, cfg.Username, cfg.Password, cfg.Database, cfg.SSLMode)

	// Configure GORM
	gormConfig := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	}

	db, err := gorm.Open(postgres.Open(dsn), gormConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Get underlying sql.DB to configure connection pool
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	// Configure connection pool for optimal performance
	sqlDB.SetMaxOpenConns(50)                  // Increased for better concurrency
	sqlDB.SetMaxIdleConns(20)                  // More idle connections for faster response
	sqlDB.SetConnMaxLifetime(10 * time.Minute) // Longer lifetime for better reuse
	sqlDB.SetConnMaxIdleTime(2 * time.Minute)  // Close idle connections after 2 minutes

	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// Auto-migrate the schema
	if err := autoMigrate(db); err != nil {
		return nil, fmt.Errorf("failed to auto-migrate: %w", err)
	}

	return db, nil
}

func autoMigrate(db *gorm.DB) error {
	if err := db.AutoMigrate(&models.URL{}); err != nil {
		return err
	}

	// Create additional indexes for performance optimization
	if err := createIndexes(db); err != nil {
		return err
	}

	return nil
}

func createIndexes(db *gorm.DB) error {
	// Index on short_code for fast lookups (already created by uniqueIndex in model)
	// Index on is_active for filtering active URLs
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_urls_is_active ON urls(is_active)").Error; err != nil {
		return err
	}

	// Composite index on short_code and is_active for the most common query
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_urls_short_code_active ON urls(short_code, is_active) WHERE is_active = true").Error; err != nil {
		return err
	}

	// Index on expires_at for cleanup operations
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_urls_expires_at ON urls(expires_at) WHERE expires_at IS NOT NULL").Error; err != nil {
		return err
	}

	// Index on created_at for analytics and reporting
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_urls_created_at ON urls(created_at)").Error; err != nil {
		return err
	}

	return nil
}
