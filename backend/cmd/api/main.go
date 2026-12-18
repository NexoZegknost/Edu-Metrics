// Command api chạy máy chủ API của EduMetrics.
//
// Biến môi trường:
//
//	PORT                 cổng lắng nghe (mặc định 8080; Render tự đặt)
//	EDUMETRICS_CATALOG   đường dẫn danh mục chỉ số; mặc định tìm data/indicators/catalog.yaml
//	                     ở thư mục hiện tại rồi lần lượt các thư mục cha
//	EDUMETRICS_WEB_DIR   thư mục bản build frontend (rỗng: chỉ chạy API)
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/NexoZegknost/Edu-Metrics/backend/internal/catalog"
	"github.com/NexoZegknost/Edu-Metrics/backend/internal/httpapi"
	"github.com/NexoZegknost/Edu-Metrics/backend/internal/version"
)

const defaultCatalog = "data/indicators/catalog.yaml"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, os.Getenv, os.Stdout, nil)
	stop()
	if err != nil {
		os.Exit(1)
	}
}

// run khởi động máy chủ và chặn đến khi ctx kết thúc hoặc máy chủ lỗi.
// ready (nếu khác nil) nhận địa chỉ thực đã lắng nghe, dùng cho test.
func run(ctx context.Context, getenv func(string) string, out io.Writer, ready chan<- string) error {
	log := slog.New(slog.NewJSONHandler(out, nil))

	path, err := catalogPath(getenv("EDUMETRICS_CATALOG"))
	if err != nil {
		log.Error("không tìm thấy danh mục chỉ số", "err", err)
		return err
	}
	cat, err := catalog.Load(path)
	if err != nil {
		log.Error("không nạp được danh mục chỉ số", "path", path, "err", err)
		return err
	}
	for _, w := range cat.Warnings {
		log.Warn("danh mục chỉ số", "warning", w)
	}

	port := getenv("PORT")
	if port == "" {
		port = "8080"
	}
	ln, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Error("không mở được cổng", "port", port, "err", err)
		return err
	}
	srv := &http.Server{
		Handler:           httpapi.NewServer(cat, log, httpapi.Options{WebDir: getenv("EDUMETRICS_WEB_DIR")}),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 16,
	}

	log.Info("EduMetrics API khởi động", "addr", ln.Addr().String(), "version", version.Version,
		"catalog", path, "indicators", len(cat.Indicators))
	errCh := make(chan error, 1)
	go func() { errCh <- srv.Serve(ln) }()
	if ready != nil {
		ready <- ln.Addr().String()
	}

	select {
	case err := <-errCh:
		log.Error("máy chủ dừng bất thường", "err", err)
		return err
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("tắt máy chủ chưa êm", "err", err)
		return err
	}
	if err := <-errCh; err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	log.Info("đã dừng máy chủ")
	return nil
}

// catalogPath trả về đường dẫn danh mục: giá trị cấu hình nếu có, nếu không thì
// tìm defaultCatalog từ thư mục hiện tại đi lên, để chạy được từ gốc repo lẫn backend/.
func catalogPath(configured string) (string, error) {
	if configured != "" {
		return configured, nil
	}
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		p := filepath.Join(dir, filepath.FromSlash(defaultCatalog))
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("không có %s ở thư mục hiện tại hay thư mục cha; đặt EDUMETRICS_CATALOG", defaultCatalog)
		}
		dir = parent
	}
}
