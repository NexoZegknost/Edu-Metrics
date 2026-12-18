# Changelog

Mọi thay đổi đáng chú ý của dự án được ghi tại đây.

Định dạng theo [Keep a Changelog](https://keepachangelog.com/vi/1.1.0/),
phiên bản theo [Semantic Versioning](https://semver.org/lang/vi/).

## [Unreleased]

## [0.2.0] - 2026-12-18

### Changed

- **BREAKING:** Viết lại backend bằng Go (Go 1.24+, `net/http`), thay cho Python. Giữ nguyên
  danh mục chỉ số và phương pháp đánh giá; API chuyển sang tiền tố `/api/v1`.
- CI chuyển sang `gofmt`, `go vet`, `go test -race`, `govulncheck` và build Docker.
- Frontend dự kiến chuyển sang Next.js + Apache ECharts.

### Added

- Middleware bảo mật: header bảo mật (CSP, HSTS, nosniff...), giới hạn kích thước request,
  bắt panic; máy chủ HTTP có timeout và tắt êm.
- Dockerfile đa tầng, ảnh chạy distroless non-root, sẵn sàng triển khai Render.
- Phương án thiết kế bảo mật (`docs/security.md`), ADR 0002 về Go + PostgreSQL.

### Removed

- Mã nguồn Python (`edumetrics` package, FastAPI).

## [0.1.0] - 2026-12-18

### Added

- Khung dự án: `backend/` (Python package `edumetrics`), `frontend/`, `docs/`, `data/`.
- Danh mục 41 chỉ số, 7 nhóm (A-G) của bộ chỉ số theo dõi chất lượng GDPT 2026 - 2030
  (`data/indicators/catalog.yaml`), kèm năm gốc, chỉ tiêu 2027, loại so sánh, căn cứ, đơn vị chủ trì
  và ghi chú các điểm cần làm rõ.
- Mô hình miền và bộ nạp danh mục có kiểm tra tính nhất quán.
- Lõi phương pháp đánh giá: tỷ lệ, bình quân gia quyền, mức hoàn thành chỉ tiêu (cả chỉ số nghịch),
  mức tiến bộ theo điểm %, chỉ số khoảng cách G với ngưỡng tương đương 0,5 điểm %, tỷ lệ chỉ số đạt.
- API FastAPI tối thiểu tra cứu nhóm và chỉ số.
- Tài liệu kiến trúc, tóm tắt bộ chỉ số, ADR lựa chọn công nghệ, quy ước đóng góp.
- CI GitHub Actions chạy ruff và pytest.

[Unreleased]: https://github.com/NexoZegknost/Edu-Metrics/compare/v0.2.0...HEAD
[0.2.0]: https://github.com/NexoZegknost/Edu-Metrics/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/NexoZegknost/Edu-Metrics/releases/tag/v0.1.0
