package domain

import (
	"errors"
	"time"
)

// Cache errors
var (
	ErrCacheNotFound = errors.New("cache key not found")
)

// URL represents a shortened URL entity
type URL struct {
	ID          string     `json:"id" db:"id"`
	OriginalURL string     `json:"original_url" db:"original_url"`
	ShortCode   string     `json:"short_code" db:"short_code"`
	ShortURL    string     `json:"short_url" db:"-"` // Computed field, not stored in DB
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty" db:"expires_at"`
	ClickCount  int64      `json:"click_count" db:"click_count"`
	IsActive    bool       `json:"is_active" db:"is_active"`
}

// URLRepository defines the contract for URL data persistence
type URLRepository interface {
	Create(url *URL) error
	GetByShortCode(shortCode string) (*URL, error)
	GetByID(id string) (*URL, error)
	Update(url *URL) (*URL, error)
	Delete(id string) (*URL, error)
	IncrementClickCount(shortCode string) (*URL, error)
}

// CacheRepository defines the contract for caching
type CacheRepository interface {
	Set(key string, value interface{}, expiration time.Duration) error
	Get(key string) (string, error)
	Delete(key string) error
	Exists(key string) bool
}

// URLService defines the business logic interface
type URLService interface {
	ShortenURL(originalURL string, customCode string, expiresAt *time.Time) (*URL, error)
	GetOriginalURL(shortCode string) (*URL, error)
	GetURLStats(id string) (*URL, error)
	DeleteURL(id string) error
	UpdateURL(id string, originalURL string, expiresAt *time.Time) (*URL, error)
}
