// Package httpapi cung cấp API HTTP (thư viện chuẩn net/http).
package httpapi

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"

	"github.com/NexoZegknost/Edu-Metrics/backend/internal/catalog"
	"github.com/NexoZegknost/Edu-Metrics/backend/internal/version"
)

// NewServer tạo handler của API, đã bọc các middleware bảo mật cơ bản.
func NewServer(cat *catalog.Catalog, log *slog.Logger) http.Handler {
	mux := http.NewServeMux()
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
	return chain(mux, recoverer(log), securityHeaders, limitBody(1<<20))
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
