package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/ali/go-0821/localization-registry-service/internal/config"
	"github.com/ali/go-0821/localization-registry-service/internal/localization/adapter"
	"github.com/ali/go-0821/localization-registry-service/internal/localization/application"
	"github.com/ali/go-0821/localization-registry-service/internal/localization/infrastructure"
	"github.com/ali/go-0821/localization-registry-service/internal/platform/httpx"
	"github.com/ali/go-0821/localization-registry-service/internal/platform/logging"
)

func main() {
	cfg := config.Load()
	log := logging.New(cfg.LogLevel)
	repo := infrastructure.NewMemoryRepository()
	svc := application.NewService(repo, infrastructure.NewMemoryStore(), infrastructure.NewMemoryBus())
	worker := application.NewWorker(svc, 64)
	rootCtx, rootCancel := context.WithCancel(context.Background())
	defer rootCancel()
	worker.Start(rootCtx)
	mux := http.NewServeMux()
	metrics := httpx.NewMetrics()
	h := adapter.NewHandler(svc)
	h.Routes(mux)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { httpx.JSON(w, 200, map[string]string{"status": "ok"}) })
	mux.HandleFunc("/readyz", func(w http.ResponseWriter, _ *http.Request) {
		if cfg.Ready {
			httpx.JSON(w, 200, map[string]string{"status": "ready"})
		} else {
			httpx.JSON(w, 503, map[string]string{"status": "not_ready"})
		}
	})
	mux.HandleFunc("/metrics", metrics.Handler)
	mw := httpx.Middleware{Metrics: metrics, Logger: log}
	server := &http.Server{Addr: cfg.Addr, Handler: mw.Chain(mux), ReadTimeout: cfg.ReadTimeout, WriteTimeout: cfg.WriteTimeout}
	go func() {
		log.Info("server_started", map[string]any{"addr": cfg.Addr})
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("server_failed", map[string]any{"error": err.Error()})
			os.Exit(1)
		}
	}()
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
	rootCancel()
	ctx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	_ = server.Shutdown(ctx)
	worker.Stop()
	log.Info("server_stopped", nil)
}
