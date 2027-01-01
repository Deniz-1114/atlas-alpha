package http

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/net/webdav"

	legacyConfig "anthology-dav/config"
	"anthology-dav/internal/adapter/inbound/http/handler"
	"anthology-dav/internal/adapter/inbound/http/middleware"
	"anthology-dav/internal/application"
	"anthology-dav/internal/infrastructure/config"
	"anthology-dav/internal/infrastructure/logger"
	"anthology-dav/live"
	"anthology-dav/stremio"
	"anthology-dav/stream"
	"anthology-dav/vfs"
	"anthology-dav/web"
	"anthology-dav/xtream"
)

// Router holds the Huma API and HTTP handler.
type Router struct {
	api  huma.API
	http http.Handler
}

// NewRouter creates a new HTTP router with all handlers registered.
func NewRouter(
	cfg *config.Config,
	pool *pgxpool.Pool,
	app *application.Application,
	log *logger.Logger,
	cache *vfs.MemoryCache,
	multiResolver *stream.MultiResolver,
	liveMgr *live.Manager,
	proxyHandler *stream.ProxyHandler,
) *Router {
	// Create Huma API with OpenAPI config
	humaConfig := huma.DefaultConfig("Atlas Server API", "1.0.0")
	humaConfig.Info.Description = "Atlas Server - Self-hosted media server API"
	humaConfig.Info.Contact = &huma.Contact{Name: "Atlas Server", URL: "https://github.com/falsisdev/atlas-server"}
	humaConfig.Servers = []*huma.Server{{URL: cfg.Server.BaseURL}}
	humaConfig.OpenAPIPath = "/openapi.json"
	humaConfig.Components.SecuritySchemes = map[string]*huma.SecurityScheme{
		"bearerAuth": {
			Type:         "http",
			Scheme:       "bearer",
			BearerFormat: "JWT",
		},
	}

	// Create Huma API with stdlib http.Handler
	mux := http.NewServeMux()
	api := humago.New(mux, humaConfig)

	// Add global middleware
	var h http.Handler = mux
	h = middleware.RecoveryMiddleware(log.Slog)(h)
	h = middleware.LoggingMiddleware(log.Slog)(h)
	h = middleware.CORSMiddleware(middleware.DefaultCORSConfig())(h)

	// Initialize handlers
	healthHandler := handler.NewHealthHandler(pool)
	mediaHandler := handler.NewMediaHandler(app)
	providerHandler := handler.NewProviderHandler(app)
	liveHandler := handler.NewLiveHandler(app)
	streamHandler := handler.NewStreamHandler(app)
	libraryHandler := handler.NewLibraryHandler(app)

	// Register all routes
	healthHandler.RegisterRoutes(api)
	mediaHandler.RegisterRoutes(api)
	providerHandler.RegisterRoutes(api)
	liveHandler.RegisterRoutes(api)
	streamHandler.RegisterRoutes(api)
	libraryHandler.RegisterRoutes(api)

	// Create legacy config for web handler
	legacyCfg := &legacyConfig.Config{
		Host:              cfg.Server.Host,
		Port:              cfg.Server.Port,
		BaseURL:           cfg.Server.BaseURL,
		TLSEnabled:        false,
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

	// Web UI handler (legacy - for API endpoints and streaming)
	webHandler := web.NewHandler(legacyCfg, cache, multiResolver)
	webHandler.SetLiveServices(liveMgr, proxyHandler)

	// Stremio handler
	stremioHandler := stremio.NewHandler("", multiResolver)

	// Xtream handler
	xtreamHandler := xtream.NewHandler("atlas", "atlas", cfg.Server.BaseURL, multiResolver,
		http.HandlerFunc(webHandler.HandleLiveStream),
		http.HandlerFunc(webHandler.HandleMediaFile),
		http.HandlerFunc(webHandler.HandleGuideXML))

	// WebDAV handler
	davHandler := &webdav.Handler{
		Prefix:     "/dav",
		FileSystem: vfs.NewAnthologyVFS(legacyCfg, cache),
		LockSystem: webdav.NewMemLS(),
	}

	// Static file server for new frontend
	staticFS := http.FileServer(http.Dir("./web/static"))
	staticHandler := http.StripPrefix("/static/", staticFS)

	// Mount web UI at root - handle before Huma for static assets
	// Create a combined handler that serves web UI for root/static paths and Huma for API paths
	combinedHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path

		// Static files for new frontend
		if strings.HasPrefix(path, "/static/") {
			staticHandler.ServeHTTP(w, r)
			return
		}

		// New frontend index.html at root
		if path == "/" {
			http.ServeFile(w, r, "./web/static/index.html")
			return
		}

		// Legacy web UI assets (logo, favicon)
		if path == "/logo.png" || path == "/favicon.ico" ||
		   path == "/assets/logo.png" || path == "/assets/favicon.ico" ||
		   strings.HasPrefix(path, "/assets/") {
			webHandler.ServeHTTP(w, r)
			return
		}

		// Legacy API endpoints (webHandler.HandleAPI)
		if strings.HasPrefix(path, "/api/") {
			webHandler.ServeHTTP(w, r)
			return
		}

		// Web UI playlist and media endpoints
		if path == "/playlist.m3u" || path == "/playlist.m3u8" {
			webHandler.HandlePlaylistM3U(w, r)
			return
		}
		if path == "/live.m3u" || path == "/live.m3u8" {
			webHandler.HandleLiveM3U(w, r)
			return
		}
		if path == "/guide.xml" || path == "/guide.xml.gz" {
			webHandler.HandleGuideXML(w, r)
			return
		}
		if strings.HasPrefix(path, "/media/file/") {
			webHandler.HandleMediaFile(w, r)
			return
		}
		if path == "/media.m3u" || path == "/media.m3u8" {
			webHandler.HandleMediaM3U(w, r)
			return
		}
		if path == "/radio.m3u" || path == "/radio.m3u8" {
			webHandler.HandleRadioM3U(w, r)
			return
		}
		if path == "/live/stream" {
			webHandler.HandleLiveStream(w, r)
			return
		}

		// Stremio endpoints
		if strings.HasPrefix(path, "/stremio/") {
			r.URL.Path = strings.TrimPrefix(path, "/stremio")
			stremioHandler.ServeHTTP(w, r)
			return
		}
		if path == "/manifest.json" || strings.HasPrefix(path, "/catalog/") || strings.HasPrefix(path, "/meta/") || strings.HasPrefix(path, "/subtitles/") {
			stremioHandler.ServeHTTP(w, r)
			return
		}

		// Stream and resolver endpoints
		if path == "/stream/resolve" {
			multiResolver.HandleResolve(w, r)
			return
		}
		if strings.HasPrefix(path, "/stream/") {
			// Stremio's stream resource lives at the same path shape as the media proxy
			if isStremioStreamPath(path) {
				stremioHandler.ServeHTTP(w, r)
				return
			}
			proxyHandler.HandleStream(w, r)
			return
		}
		if path == "/sub/resolve" {
			multiResolver.HandleSubResolve(w, r)
			return
		}
		if strings.HasPrefix(path, "/sub/") {
			proxyHandler.HandleSub(w, r)
			return
		}
		if path == "/proxy/media" {
			proxyHandler.HandleProxyMedia(w, r)
			return
		}

		// Xtream Codes-compatible API
		if path == "/player_api.php" || path == "/get.php" || path == "/xmltv.php" ||
		   strings.HasPrefix(path, "/live/") || strings.HasPrefix(path, "/movie/") || strings.HasPrefix(path, "/series/") {
			xtreamHandler.ServeHTTP(w, r)
			return
		}

		// WebDAV
		if path == "/dav" {
			http.Redirect(w, r, "/dav/", http.StatusMovedPermanently)
			return
		}
		if strings.HasPrefix(path, "/dav/") {
			davHandler.ServeHTTP(w, r)
			return
		}

		// Everything else goes to Huma API
		h.ServeHTTP(w, r)
	})

	// Apply middleware to combined handler
	var finalHandler http.Handler = combinedHandler
	finalHandler = middleware.RecoveryMiddleware(log.Slog)(finalHandler)
	finalHandler = middleware.LoggingMiddleware(log.Slog)(finalHandler)
	finalHandler = middleware.CORSMiddleware(middleware.DefaultCORSConfig())(finalHandler)

	return &Router{
		api:  api,
		http: finalHandler,
	}
}

// isStremioStreamPath reports whether a /stream/... request is Stremio's stream
// resource rather than the media proxy's.
func isStremioStreamPath(path string) bool {
	if !strings.HasPrefix(path, "/stream/") {
		return false
	}
	seg := strings.TrimPrefix(path, "/stream/")
	separator := strings.Index(seg, "/")
	if separator <= 0 || separator == len(seg)-1 {
		return false
	}
	resourceType, resourceID := seg[:separator], seg[separator+1:]
	// Stremio clients and reverse proxies do not all preserve reserved characters
	// in path IDs the same way. Decode the resource ID before dispatch and parsing.
	if decoded, err := url.PathUnescape(resourceID); err == nil {
		resourceID = decoded
	}
	if !strings.Contains(resourceID, "atlas:") || !strings.HasSuffix(resourceID, ".json") {
		return false
	}
	switch resourceType {
	case "movie", "series", "anime", "tv", "other":
		return true
	default:
		return false
	}
}

// ServeHTTP implements http.Handler.
func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.http.ServeHTTP(w, req)
}

// Start starts the HTTP server.
func (r *Router) Start(ctx context.Context, addr string) error {
	server := &http.Server{
		Addr:    addr,
		Handler: r,
	}

	errCh := make(chan error, 1)
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		return server.Shutdown(context.Background())
	}
}