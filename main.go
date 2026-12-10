package main

import (
	"embed"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"self-host-launchpad/internal/constants/json_models"
	"self-host-launchpad/internal/handlers"
	"self-host-launchpad/internal/helpers"
	"self-host-launchpad/internal/pages"
	"self-host-launchpad/internal/pages/htmx"
	"self-host-launchpad/internal/services"
	"time"

	"github.com/a-h/templ"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	apps, err := loadAppsService()
	if err != nil {
		logger.Error("load apps data", "error", err)
		os.Exit(1)
	}
	server := &http.Server{
		Addr:              ":8080",
		Handler:           newHandlerWithApps(logger, apps),
		ReadHeaderTimeout: 5 * time.Second,
	}

	logger.Info("server started", "address", server.Addr)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

//go:embed static
var staticFiles embed.FS

func loadAppsService() (*services.AppsService, error) {
	store := helpers.NewJSONFile[json_models.AppModel](filepath.Join("data", "settings.json"))
	apps := services.NewAppsService(store)
	if _, err := apps.LoadJson(); err != nil {
		return nil, err
	}
	return apps, nil
}

func newHandlerWithApps(logger *slog.Logger, apps *services.AppsService) http.Handler {
	api := handlers.NewApps(apps)
	settings := handlers.NewSettings(apps)
	mux := http.NewServeMux()
	mux.Handle("GET /{$}", templ.Handler(pages.Index()))
	mux.HandleFunc("GET /settings", settings.Page)
	mux.Handle("GET /docs", templ.Handler(pages.DocsPage()))
	mux.Handle("GET /htmx/home", templ.Handler(pages.Home()))
	mux.HandleFunc("GET /htmx/settings", settings.Fragment)
	mux.HandleFunc("GET /htmx/settings/apps/new", settings.NewForm)
	mux.HandleFunc("GET /htmx/settings/apps/{id}/nginx-config", settings.NginxConfig)
	mux.Handle("GET /htmx/docs", templ.Handler(htmx.Docs()))
	mux.Handle("GET /static/", http.FileServerFS(staticFiles))
	mux.HandleFunc("GET /api/apps", api.List)
	mux.HandleFunc("PUT /api/apps", api.SaveForm)
	mux.HandleFunc("PUT /api/settings", settings.SaveMagicDNS)
	mux.HandleFunc("POST /api/apps", api.Create)
	mux.HandleFunc("GET /api/apps/{id}", api.Get)
	mux.HandleFunc("PUT /api/apps/{id}", api.Replace)
	mux.HandleFunc("PATCH /api/apps/{id}", api.Patch)
	mux.HandleFunc("DELETE /api/apps/{id}", api.Delete)
	return requestLogger(logger, mux)
}

func requestLogger(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		response := &loggingResponseWriter{ResponseWriter: w}

		next.ServeHTTP(response, r)

		logger.Info("request",
			"status", response.statusCode(),
			"latency", time.Since(started),
			"client_ip", clientIP(r.RemoteAddr),
			"method", r.Method,
			"path", r.URL.RequestURI(),
			"bytes", response.bytes,
			"user_agent", r.UserAgent(),
		)
	})
}

type loggingResponseWriter struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (w *loggingResponseWriter) WriteHeader(status int) {
	if w.status != 0 {
		return
	}
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func (w *loggingResponseWriter) Write(data []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	n, err := w.ResponseWriter.Write(data)
	w.bytes += n
	return n, err
}

func (w *loggingResponseWriter) statusCode() int {
	if w.status == 0 {
		return http.StatusOK
	}
	return w.status
}

func clientIP(remoteAddr string) string {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		return remoteAddr
	}
	return host
}
