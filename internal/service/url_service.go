package service

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"math/big"
	"net/url"
	"strings"
	"time"

	"url-shortener/internal/domain"
	"url-shortener/internal/metrics"

	"github.com/go-kit/log"
	"github.com/go-kit/log/level"
	"github.com/google/uuid"
)

const (
	// Characters used for generating short codes
	base62Chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	// Default short code length
	defaultShortCodeLength = 6
	// Cache key prefix for URL mapping
	urlCachePrefix = "url:"
	// Cache TTL - longer for popular URLs
	defaultCacheTTL = 60 * time.Minute
	// Extended cache TTL for frequently accessed URLs
	extendedCacheTTL = 24 * time.Hour
	// Click count threshold for extended caching
	popularURLThreshold = 100
)

type urlService struct {
	urlRepo   domain.URLRepository
	cacheRepo domain.CacheRepository
	logger    log.Logger
	baseURL   string
}

// NewURLService creates a new URL service
func NewURLService(urlRepo domain.URLRepository, cacheRepo domain.CacheRepository, logger log.Logger, baseURL string) domain.URLService {
	return &urlService{
		urlRepo:   urlRepo,
		cacheRepo: cacheRepo,
		logger:    log.With(logger, "component", "url_service"),
		baseURL:   baseURL,
	}
}

func (s *urlService) ShortenURL(originalURL string, customCode string, expiresAt *time.Time) (*domain.URL, error) {
	// Validate URL
	if err := s.validateURL(originalURL); err != nil {
		level.Warn(s.logger).Log("method", "ShortenURL", "err", err, "url", originalURL)
		return nil, fmt.Errorf("invalid URL: %w", err)
	}

	// Generate or validate short code
	var shortCode string
	var err error

	if customCode != "" {
		if err := s.validateShortCode(customCode); err != nil {
			level.Warn(s.logger).Log("method", "ShortenURL", "err", err, "custom_code", customCode)
			return nil, fmt.Errorf("invalid custom code: %w", err)
		}
		shortCode = customCode
		// Check if custom code already exists
		if _, err := s.urlRepo.GetByShortCode(shortCode); err == nil {
			level.Warn(s.logger).Log("method", "ShortenURL", "err", "short code already exists", "custom_code", customCode)
			return nil, fmt.Errorf("short code already exists")
		}
	} else {
		shortCode, err = s.generateShortCode()
		if err != nil {
			level.Error(s.logger).Log("method", "ShortenURL", "err", err)
			return nil, fmt.Errorf("failed to generate short code: %w", err)
		}
	}

	// Create URL entity
	urlEntity := &domain.URL{
		ID:          uuid.New().String(),
		OriginalURL: originalURL,
		ShortCode:   shortCode,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		ExpiresAt:   expiresAt,
		ClickCount:  0,
		IsActive:    true,
	}

	// Save to database
	if err := s.urlRepo.Create(urlEntity); err != nil {
		level.Error(s.logger).Log("method", "ShortenURL", "err", err)
		return nil, fmt.Errorf("failed to save URL: %w", err)
	}

	// Set short URL
	s.setShortURL(urlEntity)

	// Cache the URL
	cacheKey := urlCachePrefix + shortCode
	if err := s.cacheURL(cacheKey, urlEntity); err != nil {
		level.Warn(s.logger).Log("method", "ShortenURL", "err", err, "short_code", shortCode)
		// Don't fail if caching fails, just log the warning
		metrics.CacheOperations.WithLabelValues("set", "error").Inc()
	} else {
		metrics.CacheOperations.WithLabelValues("set", "success").Inc()
	}

	// Record URL creation metric
	customCodeUsed := "false"
	if customCode != "" {
		customCodeUsed = "true"
	}
	metrics.URLsCreated.WithLabelValues(customCodeUsed).Inc()

	level.Info(s.logger).Log("method", "ShortenURL", "short_code", shortCode, "original_url", originalURL)
	return urlEntity, nil
}

func (s *urlService) GetOriginalURL(shortCode string) (*domain.URL, error) {
	start := time.Now()
	cacheKey := urlCachePrefix + shortCode

	// Try to get from cache first
	if cachedData, err := s.cacheRepo.Get(cacheKey); err == nil {
		var url domain.URL
		if err := json.Unmarshal([]byte(cachedData), &url); err == nil {
			// Validate cached URL is still valid (not expired)
			if s.isURLValid(&url) {
				level.Debug(s.logger).Log("method", "GetOriginalURL", "short_code", shortCode, "source", "cache")

				// Record cache hit and redirect metrics
				metrics.CacheOperations.WithLabelValues("get", "hit").Inc()
				metrics.URLRedirects.WithLabelValues("cache").Inc()

				// Record redirect timing for cache hit
				duration := time.Since(start).Seconds()
				metrics.RedirectDuration.WithLabelValues("cache", "success").Observe(duration)

				// Set short URL
				s.setShortURL(&url)

				// Increment click count asynchronously with timeout
				s.incrementClickAsync(shortCode, cacheKey)

				return &url, nil
			} else {
				// Remove invalid URL from cache
				s.cacheRepo.Delete(cacheKey)
				level.Debug(s.logger).Log("method", "GetOriginalURL", "short_code", shortCode, "action", "removed_expired_from_cache")
			}
		}
		// Record cache miss due to unmarshal error
		metrics.CacheOperations.WithLabelValues("get", "miss").Inc()
	} else {
		// Record cache miss
		metrics.CacheOperations.WithLabelValues("get", "miss").Inc()
	}

	// Get from database
	url, err := s.urlRepo.GetByShortCode(shortCode)
	if err != nil {
		level.Debug(s.logger).Log("method", "GetOriginalURL", "short_code", shortCode, "err", err)

		// Record redirect timing for error case
		duration := time.Since(start).Seconds()
		metrics.RedirectDuration.WithLabelValues("database", "error").Observe(duration)

		return nil, fmt.Errorf("URL not found: %w", err)
	}

	// Validate URL from database
	if !s.isURLValid(url) {
		level.Debug(s.logger).Log("method", "GetOriginalURL", "short_code", shortCode, "err", "URL expired or inactive")

		// Record redirect timing for expired URL
		duration := time.Since(start).Seconds()
		metrics.RedirectDuration.WithLabelValues("database", "error").Observe(duration)

		return nil, fmt.Errorf("URL has expired or is no longer active")
	}

	// Record database redirect metric
	metrics.URLRedirects.WithLabelValues("database").Inc()

	// Record redirect timing for database success
	duration := time.Since(start).Seconds()
	metrics.RedirectDuration.WithLabelValues("database", "success").Observe(duration)

	// Set short URL
	s.setShortURL(url)

	// Cache the URL BEFORE incrementing click count to avoid race conditions
	if err := s.cacheURL(cacheKey, url); err != nil {
		level.Warn(s.logger).Log("method", "GetOriginalURL", "err", err, "short_code", shortCode)
		metrics.CacheOperations.WithLabelValues("set", "error").Inc()
	} else {
		metrics.CacheOperations.WithLabelValues("set", "success").Inc()
	}

	// Increment click count asynchronously with timeout
	s.incrementClickAsync(shortCode, cacheKey)

	level.Debug(s.logger).Log("method", "GetOriginalURL", "short_code", shortCode, "source", "database")
	return url, nil
}

// isURLValid checks if URL is active and not expired
func (s *urlService) isURLValid(url *domain.URL) bool {
	// Check if URL is active
	if !url.IsActive {
		return false
	}

	// Check if URL has expired
	if url.ExpiresAt != nil && url.ExpiresAt.Before(time.Now()) {
		return false
	}

	return true
}

// incrementClickAsync increments click count atomically in DB and refreshes cache with timeout
func (s *urlService) incrementClickAsync(shortCode, cacheKey string) {
	go func() {
		// Add panic recovery
		defer func() {
			if r := recover(); r != nil {
				level.Error(s.logger).Log("method", "incrementClickAsync", "panic", r, "short_code", shortCode)
			}
		}()

		// Use channel and timeout for cancellation
		resultChan := make(chan struct {
			url *domain.URL
			err error
		}, 1)

		// Database operation in separate goroutine
		go func() {
			url, err := s.urlRepo.IncrementClickCount(shortCode)
			resultChan <- struct {
				url *domain.URL
				err error
			}{url: url, err: err}
		}()

		// Wait for either completion or timeout
		select {
		case result := <-resultChan:
			if result.err != nil {
				level.Warn(s.logger).Log("method", "incrementClickAsync", "err", result.err, "operation", "increment_click_count", "short_code", shortCode)
				return
			}

			if result.url != nil {
				// Best-effort: update cache with returned updated entity
				s.setShortURL(result.url)
				if err := s.cacheURL(cacheKey, result.url); err != nil {
					level.Warn(s.logger).Log("method", "incrementClickAsync", "err", err, "operation", "cache_update", "short_code", shortCode)
				}
			}

		case <-time.After(5 * time.Second):
			level.Warn(s.logger).Log("method", "incrementClickAsync", "err", "timeout", "short_code", shortCode)
		}
	}()
}

func (s *urlService) GetURLStats(id string) (*domain.URL, error) {
	cacheKey := "stats:" + id

	// Try to get from cache first
	if cachedData, err := s.cacheRepo.Get(cacheKey); err == nil {
		var url domain.URL
		if err := json.Unmarshal([]byte(cachedData), &url); err == nil {
			level.Debug(s.logger).Log("method", "GetURLStats", "id", id, "source", "cache")
			s.setShortURL(&url)
			return &url, nil
		}
	}

	// Get from database
	url, err := s.urlRepo.GetByID(id)
	if err != nil {
		level.Debug(s.logger).Log("method", "GetURLStats", "id", id, "err", err)
		return nil, fmt.Errorf("URL not found: %w", err)
	}

	// Set short URL
	s.setShortURL(url)

	// Cache the URL
	if err := s.cacheURL(cacheKey, url); err != nil {
		level.Warn(s.logger).Log("method", "GetURLStats", "err", err, "id", id)
	}

	level.Debug(s.logger).Log("method", "GetURLStats", "id", id, "source", "database")
	return url, nil
}

func (s *urlService) DeleteURL(id string) error {
	// Delete from database and get deleted entity for cache invalidation
	deletedURL, err := s.urlRepo.Delete(id)
	if err != nil {
		level.Error(s.logger).Log("method", "DeleteURL", "id", id, "err", err)
		return fmt.Errorf("failed to delete URL: %w", err)
	}

	// Remove from cache using the deleted entity's short code
	urlCacheKey := urlCachePrefix + deletedURL.ShortCode
	statsCacheKey := "stats:" + id

	if err := s.cacheRepo.Delete(urlCacheKey); err != nil {
		level.Warn(s.logger).Log("method", "DeleteURL", "err", err, "cache_key", urlCacheKey)
	}

	if err := s.cacheRepo.Delete(statsCacheKey); err != nil {
		level.Warn(s.logger).Log("method", "DeleteURL", "err", err, "cache_key", statsCacheKey)
	}

	level.Info(s.logger).Log("method", "DeleteURL", "id", id)
	return nil
}

func (s *urlService) UpdateURL(id string, originalURL string, expiresAt *time.Time) (*domain.URL, error) {
	// Validate URL
	if err := s.validateURL(originalURL); err != nil {
		level.Warn(s.logger).Log("method", "UpdateURL", "err", err, "url", originalURL)
		return nil, fmt.Errorf("invalid URL: %w", err)
	}

	// Get existing URL
	url, err := s.urlRepo.GetByID(id)
	if err != nil {
		level.Debug(s.logger).Log("method", "UpdateURL", "id", id, "err", err)
		return nil, fmt.Errorf("URL not found: %w", err)
	}

	// Update fields
	url.OriginalURL = originalURL
	url.ExpiresAt = expiresAt

	// Save to database and get updated entity with fresh timestamp
	updatedURL, err := s.urlRepo.Update(url)
	if err != nil {
		level.Error(s.logger).Log("method", "UpdateURL", "id", id, "err", err)
		return nil, fmt.Errorf("failed to update URL: %w", err)
	}

	// Set short URL
	s.setShortURL(updatedURL)

	// Update cache with fresh entity (includes correct updated_at)
	urlCacheKey := urlCachePrefix + updatedURL.ShortCode
	statsCacheKey := "stats:" + id

	if err := s.cacheURL(urlCacheKey, updatedURL); err != nil {
		level.Warn(s.logger).Log("method", "UpdateURL", "err", err, "short_code", updatedURL.ShortCode)
	}

	if err := s.cacheURL(statsCacheKey, updatedURL); err != nil {
		level.Warn(s.logger).Log("method", "UpdateURL", "err", err, "id", id)
	}

	level.Info(s.logger).Log("method", "UpdateURL", "id", id)
	return updatedURL, nil
}

func (s *urlService) validateURL(urlStr string) error {
	if urlStr == "" {
		return fmt.Errorf("URL cannot be empty")
	}

	parsedURL, err := url.Parse(urlStr)
	if err != nil {
		return fmt.Errorf("invalid URL format: %w", err)
	}

	if parsedURL.Scheme == "" {
		return fmt.Errorf("URL must include a scheme (http or https)")
	}

	if parsedURL.Host == "" {
		return fmt.Errorf("URL must include a host")
	}

	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return fmt.Errorf("URL scheme must be http or https")
	}

	return nil
}

func (s *urlService) validateShortCode(code string) error {
	if code == "" {
		return fmt.Errorf("short code cannot be empty")
	}

	if len(code) < 3 || len(code) > 20 {
		return fmt.Errorf("short code must be between 3 and 20 characters")
	}

	// Check if code contains only alphanumeric characters
	for _, char := range code {
		if !strings.ContainsRune(base62Chars, char) {
			return fmt.Errorf("short code can only contain alphanumeric characters")
		}
	}

	return nil
}

func (s *urlService) generateShortCode() (string, error) {
	const maxAttempts = 10

	for i := 0; i < maxAttempts; i++ {
		code, err := s.randomString(defaultShortCodeLength)
		if err != nil {
			return "", err
		}

		// Check if code already exists
		if _, err := s.urlRepo.GetByShortCode(code); err != nil {
			// Code doesn't exist, we can use it
			return code, nil
		}
	}

	return "", fmt.Errorf("failed to generate unique short code after %d attempts", maxAttempts)
}

func (s *urlService) randomString(length int) (string, error) {
	result := make([]byte, length)
	for i := range result {
		num, err := rand.Int(rand.Reader, big.NewInt(int64(len(base62Chars))))
		if err != nil {
			return "", err
		}
		result[i] = base62Chars[num.Int64()]
	}
	return string(result), nil
}

func (s *urlService) cacheURL(key string, url *domain.URL) error {
	// Use extended TTL for popular URLs
	ttl := defaultCacheTTL
	if url.ClickCount >= popularURLThreshold {
		ttl = extendedCacheTTL
		level.Debug(s.logger).Log("method", "cacheURL", "key", key, "ttl", "extended", "click_count", url.ClickCount)
	}
	return s.cacheRepo.Set(key, url, ttl)
}

// setShortURL sets the ShortURL field for a URL entity
func (s *urlService) setShortURL(url *domain.URL) {
	url.ShortURL = s.baseURL + "/" + url.ShortCode
}
