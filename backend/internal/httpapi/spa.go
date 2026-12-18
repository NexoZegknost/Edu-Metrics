package httpapi

import (
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// spaCSP cho phép tài nguyên cùng nguồn. style-src cần 'unsafe-inline' vì
// tooltip của ECharts sinh HTML có thuộc tính style; script vẫn chỉ 'self'.
const spaCSP = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; " +
	"img-src 'self' data: blob:; connect-src 'self'; font-src 'self' data:; " +
	"object-src 'none'; base-uri 'self'; form-action 'self'; frame-ancestors 'none'"

// spaHandler phục vụ bản build của frontend (Vite) từ dir. Đường dẫn không phải tệp
// tĩnh được trả về index.html để router phía trình duyệt xử lý.
func spaHandler(dir string) http.Handler {
	files := http.FileServer(http.Dir(dir))
	index := filepath.Join(dir, "index.html")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", spaCSP)
		clean := path.Clean("/" + r.URL.Path)
		if strings.HasPrefix(clean, "/api/") {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "không có tài nguyên"})
			return
		}
		full := filepath.Join(dir, filepath.FromSlash(clean))
		if info, err := os.Stat(full); err == nil && !info.IsDir() {
			if strings.HasPrefix(clean, "/assets/") {
				// Tệp trong assets/ có hash trong tên, cache lâu được.
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			}
			files.ServeHTTP(w, r)
			return
		}
		http.ServeFile(w, r, index)
	})
}
