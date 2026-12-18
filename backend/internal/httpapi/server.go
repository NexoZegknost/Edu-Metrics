// Package httpapi cung cấp API HTTP (thư viện chuẩn net/http).
package httpapi

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"

	apispec "github.com/NexoZegknost/Edu-Metrics/backend/api"
	"github.com/NexoZegknost/Edu-Metrics/backend/internal/catalog"
	"github.com/NexoZegknost/Edu-Metrics/backend/internal/version"
)

// Options cấu hình máy chủ HTTP.
type Options struct {
	// WebDir là thư mục bản build frontend; rỗng thì không phục vụ giao diện.
	WebDir string
}

// NewServer tạo handler của API, đã bọc các middleware bảo mật cơ bản.
//
// Thêm tài nguyên mới: khai báo trong api/openapi.yaml, đăng ký route ở đây
// (hoặc trong một hàm register* riêng cho từng phân hệ), viết test tương ứng.
func NewServer(cat *catalog.Catalog, log *slog.Logger, opts Options) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/openapi.yaml", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
		_, _ = w.Write(apispec.OpenAPI)
	})
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "version": version.Version})
	})
	mux.HandleFunc("GET /api/v1/groups", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, cat.Groups)
	})
	mux.HandleFunc("GET /api/v1/indicators", func(w http.ResponseWriter, r *http.Request) {
		if g := r.URL.Query().Get("group"); g != "" {
			writeJSON(w, http.StatusOK, cat.ByGroup(strings.ToUpper(g)))
			return
		}
		writeJSON(w, http.StatusOK, cat.Indicators)
	})
	mux.HandleFunc("GET /api/v1/indicators/{code}", func(w http.ResponseWriter, r *http.Request) {
		ind, ok := cat.Get(strings.ToUpper(r.PathValue("code")))
		if !ok {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "không có chỉ số"})
			return
		}
		writeJSON(w, http.StatusOK, ind)
	})
	if opts.WebDir != "" {
		mux.Handle("GET /", spaHandler(opts.WebDir))
	}
	return chain(mux, recoverer(log), securityHeaders, limitBody(1<<20))
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
