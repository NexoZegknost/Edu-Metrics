package httpapi

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
)

// Problem là thân phản hồi lỗi theo RFC 9457 (application/problem+json).
type Problem struct {
	Type      string `json:"type"`
	Title     string `json:"title"`
	Status    int    `json:"status"`
	Detail    string `json:"detail,omitempty"`
	Instance  string `json:"instance,omitempty"`
	RequestID string `json:"request_id,omitempty"`
}

// writeProblem trả lỗi theo định dạng thống nhất. title là mô tả chung của loại lỗi,
// detail là chi tiết dành cho người dùng (không chứa thông tin nội bộ).
func writeProblem(w http.ResponseWriter, r *http.Request, status int, detail string) {
	p := Problem{
		Type:      "about:blank",
		Title:     http.StatusText(status),
		Status:    status,
		Detail:    detail,
		Instance:  r.URL.Path,
		RequestID: requestIDFrom(r.Context()),
	}
	body, _ := json.Marshal(p) // Problem chỉ có chuỗi và số nguyên: không thể lỗi.
	w.Header().Set("Content-Type", "application/problem+json; charset=utf-8")
	w.Header().Del("ETag")
	w.WriteHeader(status)
	_, _ = w.Write(append(body, '\n'))
}

// writeJSON mã hóa toàn bộ thân trước khi ghi status, nên lỗi mã hóa (vd NaN) trả 500
// thay vì 200 với thân hỏng.
func writeJSON(w http.ResponseWriter, r *http.Request, log *slog.Logger, status int, v any) {
	body, err := json.Marshal(v)
	if err != nil {
		log.Error("mã hóa JSON thất bại", "path", r.URL.Path, "request_id", requestIDFrom(r.Context()), "err", err)
		writeProblem(w, r, http.StatusInternalServerError, "")
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(append(body, '\n'))
}

// writeCacheableJSON phục vụ dữ liệu ít đổi (danh mục) kèm ETag; client gửi
// If-None-Match trùng thì nhận 304 không thân. Cache-Control: no-cache buộc
// trình duyệt hỏi lại máy chủ mỗi lần nhưng không phải tải lại thân.
func writeCacheableJSON(w http.ResponseWriter, r *http.Request, log *slog.Logger, v any) {
	body, err := json.Marshal(v)
	if err != nil {
		log.Error("mã hóa JSON thất bại", "path", r.URL.Path, "request_id", requestIDFrom(r.Context()), "err", err)
		writeProblem(w, r, http.StatusInternalServerError, "")
		return
	}
	sum := sha256.Sum256(body)
	etag := `"` + hex.EncodeToString(sum[:16]) + `"`
	w.Header().Set("ETag", etag)
	w.Header().Set("Cache-Control", "no-cache")
	if etagMatch(r.Header.Get("If-None-Match"), etag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(append(body, '\n'))
}

func etagMatch(header, etag string) bool {
	for _, t := range strings.Split(header, ",") {
		t = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(t), "W/"))
		if t == etag || t == "*" {
			return true
		}
	}
	return false
}
