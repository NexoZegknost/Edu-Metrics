// Package httpapi cung cấp API HTTP (thư viện chuẩn net/http).
package httpapi

import (
	"log/slog"
	"net/http"
	"strings"

	apispec "github.com/NexoZegknost/Edu-Metrics/backend/api"
	"github.com/NexoZegknost/Edu-Metrics/backend/internal/catalog"
	"github.com/NexoZegknost/Edu-Metrics/backend/internal/domain"
	"github.com/NexoZegknost/Edu-Metrics/backend/internal/version"
)

// Options cấu hình máy chủ HTTP.
type Options struct {
	// WebDir là thư mục bản build frontend; rỗng thì không phục vụ giao diện.
	WebDir string
}

type server struct {
	cat *catalog.Catalog
	log *slog.Logger
}

// CatalogMeta là phần tra cứu của danh mục: nhãn phân tổ, đơn vị tính, loại so sánh...
type CatalogMeta struct {
	Meta          catalog.Meta                    `json:"meta"`
	Units         map[string]domain.Unit          `json:"units"`
	Breakdowns    map[string]string               `json:"breakdowns"`
	Comparability map[domain.Comparability]string `json:"comparability_types"`
	LeadUnitCodes map[string]string               `json:"lead_unit_codes"`
}

// NewServer tạo handler của API, đã bọc các middleware bảo mật cơ bản.
//
// Thêm tài nguyên mới: khai báo trong api/openapi.yaml, đăng ký route ở đây
// (hoặc trong một hàm register* riêng cho từng phân hệ), viết test tương ứng.
// Lỗi luôn trả bằng writeProblem (RFC 9457) để client xử lý một kiểu duy nhất.
func NewServer(cat *catalog.Catalog, log *slog.Logger, opts Options) http.Handler {
	s := &server{cat: cat, log: log}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/openapi.yaml", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
		_, _ = w.Write(apispec.OpenAPI)
	})
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, r, log, http.StatusOK, map[string]string{"status": "ok", "version": version.Version})
	})
	s.registerCatalog(mux)
	s.registerStats(mux)
	mux.HandleFunc("GET /api/", func(w http.ResponseWriter, r *http.Request) {
		writeProblem(w, r, http.StatusNotFound, "không có tài nguyên")
	})
	if opts.WebDir != "" {
		mux.Handle("GET /", spaHandler(opts.WebDir))
	}
	return chain(mux, requestID, accessLog(log), recoverer(log), securityHeaders, limitBody(1<<20))
}

func (s *server) registerCatalog(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/catalog/meta", func(w http.ResponseWriter, r *http.Request) {
		writeCacheableJSON(w, r, s.log, CatalogMeta{
			Meta: s.cat.Meta, Units: s.cat.Units, Breakdowns: s.cat.Breakdowns,
			Comparability: s.cat.Comparability, LeadUnitCodes: s.cat.LeadUnitCodes,
		})
	})
	mux.HandleFunc("GET /api/v1/groups", func(w http.ResponseWriter, r *http.Request) {
		writeCacheableJSON(w, r, s.log, s.cat.Groups)
	})
	mux.HandleFunc("GET /api/v1/indicators", func(w http.ResponseWriter, r *http.Request) {
		g := strings.ToUpper(r.URL.Query().Get("group"))
		if g == "" {
			writeCacheableJSON(w, r, s.log, s.cat.Indicators)
			return
		}
		if !s.cat.HasGroup(g) {
			writeProblem(w, r, http.StatusBadRequest, "nhóm chỉ số không tồn tại")
			return
		}
		writeCacheableJSON(w, r, s.log, s.cat.ByGroup(g))
	})
	mux.HandleFunc("GET /api/v1/indicators/{code}", func(w http.ResponseWriter, r *http.Request) {
		ind, ok := s.cat.Get(strings.ToUpper(r.PathValue("code")))
		if !ok {
			writeProblem(w, r, http.StatusNotFound, "không có chỉ số")
			return
		}
		writeCacheableJSON(w, r, s.log, ind)
	})
}
