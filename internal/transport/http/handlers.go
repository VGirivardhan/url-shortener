package http

import (
	"context"
	"encoding/json"
	"net/http"
	_ "net/http/pprof"
	"time"

	"url-shortener/internal/domain"
	"url-shortener/internal/service"

	httptransport "github.com/go-kit/kit/transport/http"
	"github.com/go-kit/log"
	"github.com/gorilla/mux"
)

// NewHTTPHandler creates a new HTTP handler with all routes
func NewHTTPHandler(svc domain.URLService, logger log.Logger) http.Handler {
	endpoints := service.MakeEndpoints(svc, logger)

	router := mux.NewRouter()

	// Create HTTP handlers
	shortenURLHandler := httptransport.NewServer(
		endpoints.ShortenURLEndpoint,
		decodeShortenURLRequest,
		encodeResponse,
		httptransport.ServerBefore(httptransport.PopulateRequestContext),
	)

	getURLStatsHandler := httptransport.NewServer(
		endpoints.GetURLStatsEndpoint,
		decodeGetURLStatsRequest,
		encodeResponse,
		httptransport.ServerBefore(httptransport.PopulateRequestContext),
	)

	deleteURLHandler := httptransport.NewServer(
		endpoints.DeleteURLEndpoint,
		decodeDeleteURLRequest,
		encodeResponse,
		httptransport.ServerBefore(httptransport.PopulateRequestContext),
	)

	updateURLHandler := httptransport.NewServer(
		endpoints.UpdateURLEndpoint,
		decodeUpdateURLRequest,
		encodeResponse,
		httptransport.ServerBefore(httptransport.PopulateRequestContext),
	)
	// Redirect via Go-kit endpoint with custom encoder
	redirectHandler := httptransport.NewServer(
		endpoints.RedirectEndpoint,
		decodeRedirectRequest,
		encodeRedirectResponse,
		httptransport.ServerBefore(httptransport.PopulateRequestContext),
	)
	// Register routes
	router.Handle("/api/urls", shortenURLHandler).Methods("POST")
	router.Handle("/api/urls/{id}", getURLStatsHandler).Methods("GET")
	router.Handle("/api/urls/{id}", updateURLHandler).Methods("PUT")
	router.Handle("/api/urls/{id}", deleteURLHandler).Methods("DELETE")

	// Health check endpoint
	router.HandleFunc("/health", healthCheckHandler).Methods("GET")

	// Prometheus metrics
	router.Handle("/metrics", prometheusHandler()).Methods("GET")

	// Profiling endpoints (pprof)
	router.PathPrefix("/debug/pprof/").Handler(http.DefaultServeMux)

	// Catch-all route for short codes must be last
	router.Handle("/{shortCode}", redirectHandler).Methods("GET")

	// Add middleware
	router.Use(loggingMiddleware(logger))
	router.Use(corsMiddleware)

	return router
}

// decodeShortenURLRequest decodes HTTP request to ShortenURLRequest
func decodeShortenURLRequest(_ context.Context, r *http.Request) (interface{}, error) {
	var req service.ShortenURLRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return nil, err
	}
	return req, nil
}

// decodeGetURLStatsRequest decodes HTTP request to GetURLStatsRequest
func decodeGetURLStatsRequest(_ context.Context, r *http.Request) (interface{}, error) {
	vars := mux.Vars(r)
	id := vars["id"]
	return service.GetURLStatsRequest{ID: id}, nil
}

// decodeDeleteURLRequest decodes HTTP request to DeleteURLRequest
func decodeDeleteURLRequest(_ context.Context, r *http.Request) (interface{}, error) {
	vars := mux.Vars(r)
	id := vars["id"]
	return service.DeleteURLRequest{ID: id}, nil
}

// decodeUpdateURLRequest decodes HTTP request to UpdateURLRequest
func decodeUpdateURLRequest(_ context.Context, r *http.Request) (interface{}, error) {
	vars := mux.Vars(r)
	id := vars["id"]

	var body struct {
		OriginalURL string     `json:"original_url"`
		ExpiresAt   *time.Time `json:"expires_at,omitempty"`
	}

	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		return nil, err
	}

	return service.UpdateURLRequest{
		ID:          id,
		OriginalURL: body.OriginalURL,
		ExpiresAt:   body.ExpiresAt,
	}, nil
}

// encodeResponse encodes response to HTTP response
func encodeResponse(_ context.Context, w http.ResponseWriter, response interface{}) error {
	w.Header().Set("Content-Type", "application/json")
	return json.NewEncoder(w).Encode(response)
}

// decodeRedirectRequest decodes redirect requests
func decodeRedirectRequest(_ context.Context, r *http.Request) (interface{}, error) {
	vars := mux.Vars(r)
	return service.RedirectRequest{ShortCode: vars["shortCode"]}, nil
}

// encodeRedirectResponse writes a 302 redirect or error
func encodeRedirectResponse(_ context.Context, w http.ResponseWriter, resp interface{}) error {
	r := resp.(service.RedirectResponse)
	if r.Error != "" {
		http.Error(w, "URL not found", http.StatusNotFound)
		return nil
	}
	w.Header().Set("Location", r.Location)
	w.WriteHeader(http.StatusFound)
	return nil
}

// healthCheckHandler handles health check requests
func healthCheckHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status":    "healthy",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}
