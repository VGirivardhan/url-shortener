package service

import (
	"context"
	"time"

	"url-shortener/internal/domain"

	"github.com/go-kit/kit/endpoint"
	kitprometheus "github.com/go-kit/kit/metrics/prometheus"
	"github.com/go-kit/log"
	stdprometheus "github.com/prometheus/client_golang/prometheus"
)

// Endpoints holds all the endpoints for the URL service
type Endpoints struct {
	ShortenURLEndpoint     endpoint.Endpoint
	GetOriginalURLEndpoint endpoint.Endpoint
	GetURLStatsEndpoint    endpoint.Endpoint
	DeleteURLEndpoint      endpoint.Endpoint
	UpdateURLEndpoint      endpoint.Endpoint
	RedirectEndpoint       endpoint.Endpoint
}

var (
	endpointRequests = kitprometheus.NewCounterFrom(
		stdprometheus.CounterOpts{
			Namespace: "url_shortener",
			Subsystem: "endpoint",
			Name:      "requests_total",
			Help:      "Total endpoint requests",
		},
		[]string{"endpoint", "outcome"},
	)

	endpointLatency = kitprometheus.NewSummaryFrom(
		stdprometheus.SummaryOpts{
			Namespace: "url_shortener",
			Subsystem: "endpoint",
			Name:      "request_duration_seconds",
			Help:      "Endpoint request duration in seconds",
		},
		[]string{"endpoint"},
	)
)

// instrument wraps an endpoint to record metrics.
func instrument(name string, ep endpoint.Endpoint) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		start := time.Now()
		resp, err := ep(ctx, request)

		outcome := "success"
		if err != nil {
			outcome = "error"
		} else {
			// Inspect common response shapes that carry an Error field
			switch r := resp.(type) {
			case ShortenURLResponse:
				if r.Error != "" {
					outcome = "error"
				}
			case GetOriginalURLResponse:
				if r.Error != "" {
					outcome = "error"
				}
			case GetURLStatsResponse:
				if r.Error != "" {
					outcome = "error"
				}
			case DeleteURLResponse:
				if r.Error != "" || !r.Success {
					outcome = "error"
				}
			case UpdateURLResponse:
				if r.Error != "" {
					outcome = "error"
				}
			case RedirectResponse:
				if r.Error != "" {
					outcome = "error"
				}
			}
		}

		endpointRequests.With("endpoint", name, "outcome", outcome).Add(1)
		endpointLatency.With("endpoint", name).Observe(time.Since(start).Seconds())
		return resp, err
	}
}

// MakeEndpoints creates all endpoints for the URL service
func MakeEndpoints(svc domain.URLService, logger log.Logger) Endpoints {
	return Endpoints{
		ShortenURLEndpoint:     instrument("shorten_url", makeShortenURLEndpoint(svc)),
		GetOriginalURLEndpoint: instrument("get_original_url", makeGetOriginalURLEndpoint(svc)),
		GetURLStatsEndpoint:    instrument("get_url_stats", makeGetURLStatsEndpoint(svc)),
		DeleteURLEndpoint:      instrument("delete_url", makeDeleteURLEndpoint(svc)),
		UpdateURLEndpoint:      instrument("update_url", makeUpdateURLEndpoint(svc)),
		RedirectEndpoint:       instrument("redirect", makeRedirectEndpoint(svc)),
	}
}

// ShortenURLRequest holds the request data for shortening a URL
type ShortenURLRequest struct {
	OriginalURL string     `json:"original_url"`
	CustomCode  string     `json:"custom_code,omitempty"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
}

// ShortenURLResponse holds the response data for shortening a URL
type ShortenURLResponse struct {
	URL   *domain.URL `json:"url,omitempty"`
	Error string      `json:"error,omitempty"`
}

func makeShortenURLEndpoint(svc domain.URLService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(ShortenURLRequest)
		url, err := svc.ShortenURL(req.OriginalURL, req.CustomCode, req.ExpiresAt)
		if err != nil {
			return ShortenURLResponse{Error: err.Error()}, nil
		}
		return ShortenURLResponse{URL: url}, nil
	}
}

// GetOriginalURLRequest holds the request data for getting original URL
type GetOriginalURLRequest struct {
	ShortCode string `json:"short_code"`
}

// GetOriginalURLResponse holds the response data for getting original URL
type GetOriginalURLResponse struct {
	URL   *domain.URL `json:"url,omitempty"`
	Error string      `json:"error,omitempty"`
}

func makeGetOriginalURLEndpoint(svc domain.URLService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(GetOriginalURLRequest)
		url, err := svc.GetOriginalURL(req.ShortCode)
		if err != nil {
			return GetOriginalURLResponse{Error: err.Error()}, nil
		}
		return GetOriginalURLResponse{URL: url}, nil
	}
}

// GetURLStatsRequest holds the request data for getting URL stats
type GetURLStatsRequest struct {
	ID string `json:"id"`
}

// GetURLStatsResponse holds the response data for getting URL stats
type GetURLStatsResponse struct {
	URL   *domain.URL `json:"url,omitempty"`
	Error string      `json:"error,omitempty"`
}

func makeGetURLStatsEndpoint(svc domain.URLService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(GetURLStatsRequest)
		url, err := svc.GetURLStats(req.ID)
		if err != nil {
			return GetURLStatsResponse{Error: err.Error()}, nil
		}
		return GetURLStatsResponse{URL: url}, nil
	}
}

// DeleteURLRequest holds the request data for deleting a URL
type DeleteURLRequest struct {
	ID string `json:"id"`
}

// DeleteURLResponse holds the response data for deleting a URL
type DeleteURLResponse struct {
	Success bool   `json:"success"`
	Error   string `json:"error,omitempty"`
}

func makeDeleteURLEndpoint(svc domain.URLService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(DeleteURLRequest)
		err := svc.DeleteURL(req.ID)
		if err != nil {
			return DeleteURLResponse{Success: false, Error: err.Error()}, nil
		}
		return DeleteURLResponse{Success: true}, nil
	}
}

// UpdateURLRequest holds the request data for updating a URL
type UpdateURLRequest struct {
	ID          string     `json:"id"`
	OriginalURL string     `json:"original_url"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
}

// UpdateURLResponse holds the response data for updating a URL
type UpdateURLResponse struct {
	URL   *domain.URL `json:"url,omitempty"`
	Error string      `json:"error,omitempty"`
}

func makeUpdateURLEndpoint(svc domain.URLService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(UpdateURLRequest)
		url, err := svc.UpdateURL(req.ID, req.OriginalURL, req.ExpiresAt)
		if err != nil {
			return UpdateURLResponse{Error: err.Error()}, nil
		}
		return UpdateURLResponse{URL: url}, nil
	}
}

// RedirectRequest holds the request data for redirection
type RedirectRequest struct {
	ShortCode string `json:"short_code"`
}

// RedirectResponse holds the response for redirection
type RedirectResponse struct {
	Location string `json:"location,omitempty"`
	Error    string `json:"error,omitempty"`
}

func makeRedirectEndpoint(svc domain.URLService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(RedirectRequest)
		u, err := svc.GetOriginalURL(req.ShortCode)
		if err != nil {
			return RedirectResponse{Error: err.Error()}, nil
		}
		return RedirectResponse{Location: u.OriginalURL}, nil
	}
}
