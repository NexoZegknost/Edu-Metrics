// Command api chạy máy chủ API của EduMetrics.
//
// Biến môi trường:
//
//	PORT                 cổng lắng nghe (mặc định 8080; Render tự đặt)
//	EDUMETRICS_CATALOG   đường dẫn danh mục chỉ số (mặc định ../data/indicators/catalog.yaml)
//	EDUMETRICS_WEB_DIR   thư mục bản build frontend (rỗng: chỉ chạy API)
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/NexoZegknost/Edu-Metrics/backend/internal/catalog"
	"github.com/NexoZegknost/Edu-Metrics/backend/internal/httpapi"
	"github.com/NexoZegknost/Edu-Metrics/backend/internal/version"
)

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	cat, err := catalog.Load(getenv("EDUMETRICS_CATALOG", "../data/indicators/catalog.yaml"))
	if err != nil {
		log.Error("không nạp được danh mục chỉ số", "err", err)
		os.Exit(1)
	}

	srv := &http.Server{
		Addr:              ":" + getenv("PORT", "8080"),
		Handler:           httpapi.NewServer(cat, log, httpapi.Options{WebDir: os.Getenv("EDUMETRICS_WEB_DIR")}),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 16,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Info("EduMetrics API khởi động", "addr", srv.Addr, "version", version.Version,
			"indicators", len(cat.Indicators))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("máy chủ dừng bất thường", "err", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
	log.Info("đã dừng máy chủ")
}
