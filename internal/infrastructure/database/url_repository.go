package database

import (
	"fmt"
	"time"

	"url-shortener/internal/domain"
	"url-shortener/internal/infrastructure/database/models"

	"github.com/go-kit/log"
	"github.com/go-kit/log/level"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type urlRepository struct {
	db     *gorm.DB
	logger log.Logger
}

// NewURLRepository creates a new URL repository using GORM
func NewURLRepository(db *gorm.DB, logger log.Logger) domain.URLRepository {
	return &urlRepository{
		db:     db,
		logger: log.With(logger, "component", "url_repository"),
	}
}

func (r *urlRepository) Create(url *domain.URL) error {
	// Convert domain URL to GORM model
	gormURL := &models.URL{
		ID:          url.ID,
		OriginalURL: url.OriginalURL,
		ShortCode:   url.ShortCode,
		CreatedAt:   url.CreatedAt,
		UpdatedAt:   url.UpdatedAt,
		ExpiresAt:   url.ExpiresAt,
		ClickCount:  url.ClickCount,
		IsActive:    url.IsActive,
	}

	if err := r.db.Create(gormURL).Error; err != nil {
		level.Error(r.logger).Log("method", "Create", "err", err)
		return fmt.Errorf("failed to create URL: %w", err)
	}

	level.Info(r.logger).Log("method", "Create", "short_code", url.ShortCode)
	return nil
}

func (r *urlRepository) GetByShortCode(shortCode string) (*domain.URL, error) {
	var gormURL models.URL

	if err := r.db.Where("short_code = ? AND is_active = ?", shortCode, true).First(&gormURL).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			level.Debug(r.logger).Log("method", "GetByShortCode", "short_code", shortCode, "result", "not_found")
			return nil, fmt.Errorf("URL not found")
		}
		level.Error(r.logger).Log("method", "GetByShortCode", "err", err)
		return nil, fmt.Errorf("failed to get URL: %w", err)
	}

	// Convert GORM URL to domain URL
	url := r.gormToDomainURL(gormURL)

	// Check if URL has expired
	if url.ExpiresAt != nil && url.ExpiresAt.Before(time.Now()) {
		level.Debug(r.logger).Log("method", "GetByShortCode", "short_code", shortCode, "result", "expired")
		return nil, fmt.Errorf("URL has expired")
	}

	level.Debug(r.logger).Log("method", "GetByShortCode", "short_code", shortCode, "result", "found")
	return url, nil
}

// Helper method to convert GORM URL to domain URL
func (r *urlRepository) gormToDomainURL(gormURL models.URL) *domain.URL {
	return &domain.URL{
		ID:          gormURL.ID,
		OriginalURL: gormURL.OriginalURL,
		ShortCode:   gormURL.ShortCode,
		CreatedAt:   gormURL.CreatedAt,
		UpdatedAt:   gormURL.UpdatedAt,
		ExpiresAt:   gormURL.ExpiresAt,
		ClickCount:  gormURL.ClickCount,
		IsActive:    gormURL.IsActive,
	}
}

func (r *urlRepository) GetByID(id string) (*domain.URL, error) {
	var gormURL models.URL

	if err := r.db.Where("id = ?", id).First(&gormURL).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			level.Debug(r.logger).Log("method", "GetByID", "id", id, "result", "not_found")
			return nil, fmt.Errorf("URL not found")
		}
		level.Error(r.logger).Log("method", "GetByID", "err", err)
		return nil, fmt.Errorf("failed to get URL: %w", err)
	}

	// Convert GORM URL to domain URL
	url := r.gormToDomainURL(gormURL)

	level.Debug(r.logger).Log("method", "GetByID", "id", id, "result", "found")
	return url, nil
}

func (r *urlRepository) Update(url *domain.URL) (*domain.URL, error) {
	var updatedGormURL models.URL

	err := r.db.Transaction(func(tx *gorm.DB) error {
		updateData := &models.URL{
			OriginalURL: url.OriginalURL,
			ExpiresAt:   url.ExpiresAt,
			IsActive:    url.IsActive,
		}

		result := tx.Model(&models.URL{}).
			Where("id = ?", url.ID).
			Select("original_url", "expires_at", "is_active", "updated_at").
			Updates(updateData).
			Clauses(clause.Returning{}).
			Scan(&updatedGormURL)

		if result.Error != nil {
			return result.Error
		}

		// Check if any rows were affected (record exists check)
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}

		return nil
	})

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			level.Debug(r.logger).Log("method", "Update", "id", url.ID, "result", "not_found")
			return nil, fmt.Errorf("URL not found")
		}
		level.Error(r.logger).Log("method", "Update", "err", err)
		return nil, fmt.Errorf("failed to update URL: %w", err)
	}

	// Convert to domain entity
	updatedURL := r.gormToDomainURL(updatedGormURL)
	level.Info(r.logger).Log("method", "Update", "id", url.ID)
	return updatedURL, nil
}

func (r *urlRepository) Delete(id string) (*domain.URL, error) {
	var deletedGormURL models.URL

	err := r.db.Transaction(func(tx *gorm.DB) error {
		updateData := &models.URL{
			IsActive: false,
		}

		result := tx.Model(&models.URL{}).
			Where("id = ?", id).
			Select("is_active", "updated_at").
			Updates(updateData).
			Clauses(clause.Returning{}).
			Scan(&deletedGormURL)

		if result.Error != nil {
			return result.Error
		}

		// Check if any rows were affected
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}

		return nil
	})

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			level.Debug(r.logger).Log("method", "Delete", "id", id, "result", "not_found")
			return nil, fmt.Errorf("URL not found")
		}
		level.Error(r.logger).Log("method", "Delete", "err", err)
		return nil, fmt.Errorf("failed to delete URL: %w", err)
	}

	deletedURL := r.gormToDomainURL(deletedGormURL)
	level.Info(r.logger).Log("method", "Delete", "id", id)
	return deletedURL, nil
}

func (r *urlRepository) IncrementClickCount(shortCode string) (*domain.URL, error) {
	var updatedGormURL models.URL
	result := r.db.Model(&models.URL{}).
		Where("short_code = ? AND is_active = ?", shortCode, true).
		Update("click_count", gorm.Expr("click_count + 1")).
		Clauses(clause.Returning{}).
		Scan(&updatedGormURL)

	if result.Error != nil {
		level.Error(r.logger).Log("method", "IncrementClickCount", "err", result.Error)
		return nil, fmt.Errorf("failed to increment click count: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		level.Debug(r.logger).Log("method", "IncrementClickCount", "short_code", shortCode, "result", "not_found")
		return nil, fmt.Errorf("URL not found or inactive")
	}

	url := r.gormToDomainURL(updatedGormURL)
	level.Debug(r.logger).Log("method", "IncrementClickCount", "short_code", shortCode, "click_count", url.ClickCount)
	return url, nil
}
