package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"self-host-launchpad/internal/constants/json_models"
	"self-host-launchpad/internal/handlers"
	"self-host-launchpad/internal/helpers"
	"self-host-launchpad/internal/services"
	"time"
)

func Run() error {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	apps, err := loadAppsService()
	if err != nil {
		return fmt.Errorf("load apps data: %w", err)
	}
	server := &http.Server{
		Addr:              ":8080",
		Handler:           newHandlerWithApps(logger, apps),
		ReadHeaderTimeout: 5 * time.Second,
	}

	logger.Info("server started", "address", server.Addr)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve HTTP: %w", err)
	}
	return nil
}

func loadAppsService() (*services.AppsService, error) {
	store := helpers.NewJSONFile[json_models.AppModel](filepath.Join("data", "settings.json"))
	apps := services.NewAppsService(store)
	config, err := apps.LoadJson()
	if err != nil {
		return nil, err
	}
	if config.Settings.Protocol == "tailcat" {
		return apps, nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	status := services.GetStatus(ctx)
	if status.MagicDNSName == "" || status.MagicDNSName == config.Settings.MagicDNSBaseUrl {
		return apps, nil
	}
	config.Settings.MagicDNSBaseUrl = status.MagicDNSName
	if err := apps.SaveSettings(config.Settings); err != nil {
		return nil, err
	}
	return apps, nil
}

func newHandlerWithApps(logger *slog.Logger, apps *services.AppsService) http.Handler {
	api := handlers.NewApps(apps)
	backups := services.NewBackupService(apps)
	sshKeys := services.NewSSHKeyService(services.CommandService{})
	settings := handlers.NewSettings(apps, backups, sshKeys)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", settings.HomePage)
	mux.HandleFunc("GET /settings", settings.Page)
	mux.HandleFunc("GET /docs", settings.DocsPage)
	mux.HandleFunc("GET /backups", settings.BackupsPage)
	mux.HandleFunc("GET /htmx/home", settings.HomeFragment)
	mux.HandleFunc("GET /htmx/settings", settings.Fragment)
	mux.HandleFunc("GET /htmx/settings/apps/new", settings.NewForm)
	mux.HandleFunc("GET /htmx/settings/actions/{action}", settings.ActionModal)
	mux.HandleFunc("GET /htmx/settings/apps/{id}/nginx-config", settings.NginxConfig)
	mux.HandleFunc("GET /htmx/docs", settings.DocsFragment)
	mux.HandleFunc("GET /htmx/backups", settings.BackupsFragment)
	mux.HandleFunc("GET /htmx/backups/internal/new", settings.NewInternalBackupDestination)
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	mux.HandleFunc("GET /api/apps", api.List)
	mux.HandleFunc("PUT /api/apps", api.SaveForm)
	mux.HandleFunc("PUT /api/apps/order", api.Reorder)
	mux.HandleFunc("PUT /api/settings", settings.SaveMagicDNS)
	mux.HandleFunc("POST /api/backups/destinations", settings.SaveBackupDestination)
	mux.HandleFunc("PUT /api/backups/destinations/internal", settings.SaveInternalBackupDestination)
	mux.HandleFunc("DELETE /api/backups/destinations/internal/{id}", settings.DeleteInternalBackupDestination)
	mux.HandleFunc("POST /api/backups/ssh-key", settings.CreateBackupSSHKey)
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
