package main

import (
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/go-kit/log"
	"github.com/go-kit/log/level"
	"github.com/grafana/pyroscope-go"
	"github.com/joho/godotenv"

	"url-shortener/internal/config"
	"url-shortener/internal/infrastructure/database"
	"url-shortener/internal/infrastructure/redis"
	"url-shortener/internal/service"
	httpTransport "url-shortener/internal/transport/http"
)

func main() {
	// Load environment variables
	_ = godotenv.Load()

	// Initialize logger
	var logger log.Logger
	{
		logger = log.NewLogfmtLogger(os.Stderr)
		logger = log.With(logger, "ts", log.DefaultTimestampUTC)
		logger = log.With(logger, "caller", log.DefaultCaller)
	}

	// Initialize Pyroscope for continuous profiling
	_, err := pyroscope.Start(pyroscope.Config{
		ApplicationName: "url-shortener",
		ServerAddress:   "http://pyroscope:4040",
		Logger:          pyroscope.StandardLogger,
		ProfileTypes: []pyroscope.ProfileType{
			pyroscope.ProfileCPU,
			pyroscope.ProfileAllocObjects,
			pyroscope.ProfileAllocSpace,
			pyroscope.ProfileInuseObjects,
			pyroscope.ProfileInuseSpace,
		},
	})
	if err != nil {
		level.Warn(logger).Log("msg", "failed to start pyroscope", "err", err)
	} else {
		level.Info(logger).Log("msg", "pyroscope profiling started")
	}

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		level.Error(logger).Log("err", err)
		os.Exit(1)
	}

	// Initialize database
	db, err := database.NewPostgresDB(cfg.Database)
	if err != nil {
		level.Error(logger).Log("err", err)
		os.Exit(1)
	}
	// Get underlying sql.DB to manage connections properly
	sqlDB, err := db.DB()
	if err != nil {
		level.Error(logger).Log("err", err)
		os.Exit(1)
	}
	defer sqlDB.Close()

	// Initialize Redis
	redisClient, err := redis.NewRedisClient(cfg.Redis)
	if err != nil {
		level.Error(logger).Log("err", err)
		os.Exit(1)
	}
	defer redisClient.Close()

	// Initialize repositories
	urlRepo := database.NewURLRepository(db, logger)
	cacheRepo := redis.NewCacheRepository(redisClient, logger)

	// Initialize service
	urlService := service.NewURLService(urlRepo, cacheRepo, logger, cfg.App.BaseURL)

	// Initialize HTTP transport
	httpHandler := httpTransport.NewHTTPHandler(urlService, logger)

	// Start HTTP server
	httpAddr := fmt.Sprintf(":%s", cfg.Server.Port)
	httpServer := &http.Server{
		Addr:    httpAddr,
		Handler: httpHandler,
	}

	errs := make(chan error)
	go func() {
		c := make(chan os.Signal, 1)
		signal.Notify(c, syscall.SIGINT, syscall.SIGTERM)
		errs <- fmt.Errorf("%s", <-c)
	}()

	go func() {
		level.Info(logger).Log("transport", "HTTP", "addr", httpAddr)
		errs <- httpServer.ListenAndServe()
	}()

	level.Error(logger).Log("exit", <-errs)
}
