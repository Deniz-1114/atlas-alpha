package di

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	legacyConfig "anthology-dav/config"
	"anthology-dav/internal/adapter/inbound/http"
	"anthology-dav/internal/adapter/outbound/persistence"
	"anthology-dav/internal/application"
	"anthology-dav/internal/domain/provider"
	"anthology-dav/internal/infrastructure/config"
	"anthology-dav/internal/infrastructure/database"
	"anthology-dav/internal/infrastructure/logger"
	"anthology-dav/internal/infrastructure/telemetry"
	"anthology-dav/live"
	"anthology-dav/stream"
	"anthology-dav/vfs"
)

// Container holds all wired dependencies. Build once at startup.
type Container struct {
	Config       *config.Config
	Pool         *pgxpool.Pool
	Logger       *logger.Logger
	TelemetryShutdown func(context.Context) error
	Router       *http.Router
	App          *application.Application
}

// NewContainer wires all dependencies.
func NewContainer(ctx context.Context) (*Container, error) {
	// Load config
	cfg, err := config.Load(".")
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}

	// Logger
	log, err := logger.New(cfg.Log)
	if err != nil {
		return nil, fmt.Errorf("create logger: %w", err)
	}

	// Telemetry
	telemetryShutdown, err := telemetry.Setup(ctx, cfg.Telemetry)
	if err != nil {
		log.Slog.Warn("telemetry setup failed", "error", err)
	}

	// Database
	pool, err := database.NewPostgres(ctx, cfg.Database)
	if err != nil {
		return nil, fmt.Errorf("connect database: %w", err)
	}

	// Persistence repositories
	mediaRepo := persistence.NewPostgresMediaRepo(pool)
	providerRepo := persistence.NewPostgresProviderRepo(pool)
	liveRepo := persistence.NewPostgresLiveRepo(pool)
	libraryRepo := persistence.NewPostgresLibraryRepo(pool)
	watchlistRepo := persistence.NewPostgresWatchlistRepo(pool)

	// Web UI dependencies
	cache := vfs.NewMemoryCache()

	// Create legacy config for web handler
	legacyCfg := toLegacyConfig(&cfg)

	proxyHandler := stream.NewProxyHandler(legacyCfg, cache)
	multiResolver := stream.NewMultiResolver(proxyHandler)
	liveMgr := live.NewManager()

	// Application
	app := application.NewApplication(
		mediaRepo,
		providerRepo,
		liveRepo,
		libraryRepo,
		watchlistRepo,
		map[string]provider.ProviderInterface{}, // providers would be registered here
		nil, // streamResolver
		nil, // streamProber
		log.Logger,
	)

	// HTTP Router
	router := http.NewRouter(&cfg, pool, app, log, cache, multiResolver, liveMgr, proxyHandler)

	return &Container{
		Config:            &cfg,
		Pool:              pool,
		Logger:            log,
		TelemetryShutdown: telemetryShutdown,
		Router:            router,
		App:               app,
	}, nil
}

// toLegacyConfig converts new infrastructure config to legacy config for web handler
func toLegacyConfig(cfg *config.Config) *legacyConfig.Config {
	return &legacyConfig.Config{
		Host:              cfg.Server.Host,
		Port:              cfg.Server.Port,
		BaseURL:           cfg.Server.BaseURL,
		TLSEnabled:        false, // TODO: add TLS config
		AdminTokenActive:  cfg.Auth.AdminToken != "",
		UserAgent:         "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36",
		CatalogTTL:        1 * time.Hour,
		DetailsTTL:        6 * time.Hour,
		StreamTTL:         15 * time.Minute,
		WatchlistPath:     "./data/watchlist.json",
		LibraryPath:       "./data/library.json",
		MultiUser:         cfg.Auth.Enabled,
		DBPath:            "./data/anthology.db",
		AllowRegistration: true,
	}
}

// Close gracefully shuts down all resources.
func (c *Container) Close(ctx context.Context) error {
	if c.Pool != nil {
		c.Pool.Close()
	}
	if c.Logger != nil {
		c.Logger.Sync()
	}
	if c.TelemetryShutdown != nil {
		return c.TelemetryShutdown(ctx)
	}
	return nil
}