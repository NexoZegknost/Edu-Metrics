# Changelog

Mọi thay đổi đáng chú ý của dự án được ghi tại đây.

Định dạng theo [Keep a Changelog](https://keepachangelog.com/vi/1.1.0/),
phiên bản theo [Semantic Versioning](https://semver.org/lang/vi/).

## [Unreleased]

### Added

- Phân hệ thống kê `backend/internal/stats` (chỉ thư viện chuẩn, giá trị test đối chiếu SciPy):
  - thống kê mô tả: trung bình có trọng số, phân vị kiểu 7, độ lệch chuẩn, hệ số biến thiên, độ lệch, độ nhọn,
    biểu đồ tần suất Freedman–Diaconis, ngoại lai Tukey và điểm z vững, xếp hạng;
  - thống kê suy diễn: khoảng Wilson, kiểm định hai tỷ lệ (khoảng Newcombe, Cohen h), khi bình phương đồng nhất,
    t Welch, tương quan Pearson/Spearman và ma trận tương quan, hiệu chỉnh Benjamini–Hochberg, biểu đồ phễu Spiegelhalter,
    phân rã đóng góp từng đơn vị vào thay đổi tỷ lệ chung;
  - xu hướng và dự báo: hồi quy tuyến tính hoặc logit, Mann–Kendall và độ dốc Sen, khoảng dự báo, xác suất đạt chỉ tiêu.
- API `POST /api/v1/stats/{describe,proportions,compare-proportions,compare-means,correlation,correlation-matrix,forecast,contributions}`,
  lỗi theo RFC 9457 (`application/problem+json`).
- Trang **Phân tích thống kê** (`/thong-ke`) với 5 phần: Toàn cảnh, Thống kê mô tả, So sánh đơn vị, Xu hướng và dự báo,
  Tương quan; nhận xét tự động bằng lời; nhập dữ liệu dán từ Excel; đang dùng dữ liệu mẫu.
- Bộ biểu đồ phong cách văn bản hành chính (Times New Roman, màu trầm, chú giải, đường tham chiếu trong chú giải, chống đè chữ)
  và nút xuất PNG/SVG cho từng biểu đồ.
- Tài liệu `docs/statistics.md`.

## [0.4.0] - 2026-12-18

Sửa các điểm trong báo cáo đánh giá v0.2.0 (H1-H4, M1-M5, L1-L5) trước khi dựng lược đồ PostgreSQL.

### Changed

- **BREAKING:** Mô hình chỉ số bốn tầng: chỉ số → thành phần → phân tổ → giá trị theo năm (ADR 0004).
  - Mỗi thành phần có chiều, đơn vị tính, phân tổ, loại so sánh, tính chất bổ sung riêng và cờ
    `monitor_only` (chỉ theo dõi, không có chỉ tiêu). Chỉ số đơn giản có một thành phần `main`.
  - B2, B3, B4, D3: "tỷ lệ chưa đạt / không hoàn thành" thành thành phần nghịch chỉ theo dõi; tách D1
    (đạt chuẩn / trên chuẩn), D2, B8 (điểm so với cả nước, đơn vị `index` / tỷ lệ bài từ 5,0), D6, G3.
  - Mã phân tổ chuẩn dùng chung kèm nhãn (`TOTAL`, `TH`, `THCS`, `THPT`, `L1`, `L6`, `TOAN`, `VAN`,
    `ANH`, `M1`-`M3`, `SAU_THCS`, `SAU_THPT`, `AI`, `NLS`); `values[thành_phần][phân_tổ]`.
  - `target_2027` thay bằng `targets` theo năm trong giai đoạn `meta.period` (2026-2030).
  - Đơn vị tính (`units`) mang ngưỡng tương đương và miền giá trị; `meta` có kiểu; loại so sánh lấy từ dữ liệu.
- **BREAKING:** API: `Indicator` có `components`, `targets`, `values` lồng hai cấp; lỗi theo RFC 9457
  (`application/problem+json`, thay schema `Error`); `?group=` sai trả 400.
- **BREAKING:** `analytics.Evaluate(rule, input)` trả `(Result, error)`; ngưỡng tương đương là tham số
  (`Rule`, `RuleFor`), `ProgressPP` đổi tên thành `Progress`.
- Toolchain Go thống nhất 1.27.5 ở `go.mod`, CI và Dockerfile (Go 1.24 đã hết hỗ trợ); CI kiểm tra khớp nhau.
- Action GitHub ghim theo SHA (checkout v7.0.1, setup-go v7.1.0, setup-node v7.2.0); govulncheck ghim v1.11.0.
- Giao diện đọc chỉ tiêu theo năm, biểu đồ theo từng thành phần và phân tổ, nhãn phân tổ lấy từ danh mục.
- Lộ trình trong `docs/architecture.md` sắp xếp lại sau v0.4.0.

### Added

- `GET /api/v1/catalog/meta`: thông tin chung, nhãn phân tổ, đơn vị tính, loại so sánh, đơn vị chủ trì.
- `X-Request-ID` cho mọi phản hồi, log truy cập một dòng mỗi request; `ETag` + `If-None-Match` (304)
  cho tài nguyên danh mục.
- Kiểm tra danh mục chặt: tên trường sai là lỗi, khóa giá trị phải là thành phần và phân tổ đã khai báo,
  giá trị trong miền của đơn vị, năm chỉ tiêu trong giai đoạn, luôn đối chiếu đơn vị chủ trì; gom hết lỗi
  báo một lần. Cảnh báo (không chặn) khi năm gốc và chỉ tiêu không có phân tổ chung (E2), ghi log khi khởi động.
- Test bất biến cho danh mục + bản tóm tắt có chủ đích (`go test ./internal/catalog -update`), test biên,
  `FuzzEvaluateJSONSafe`, `FuzzParse`, test cho `cmd/api`.
- Dependabot cho Go modules, npm, GitHub Actions, Docker.
- ADR 0004 về mô hình chỉ số; hướng dẫn sửa danh mục trong README.

### Fixed

- Mức hoàn thành trả `+Inf` khi chỉ số nghịch có thực hiện bằng 0 hoặc chỉ tiêu bằng 0, làm hỏng JSON.
  Nay để trống mức hoàn thành và kết luận đạt/chưa đạt bằng so sánh trực tiếp; không bao giờ trả Inf/NaN.
- `writeJSON` ghi status 200 trước khi mã hóa, nên lỗi mã hóa cho ra 200 với thân hỏng; nay trả 500.
- Panic trả `text/plain`; nay cùng định dạng lỗi với các lỗi khác.
- `main.go` gọi `os.Exit` trong goroutine (bỏ qua `defer`) và bỏ qua lỗi `Shutdown`; đường dẫn danh mục
  mặc định phụ thuộc thư mục chạy (nay tìm từ thư mục hiện tại lên các thư mục cha).
- Danh mục: D1 có `tren_chuan` ngoài phân tổ, D4 và E2 lệch khóa giữa năm gốc và chỉ tiêu, các trường
  `supplementary_parts`, `comparability_parts` bị bỏ qua im lặng.
- Trang Tổng quan đếm 0 chỉ số có chỉ tiêu 2027 (vị trí trong mảng bị truyền nhầm làm năm).

### Security

- `docs/security.md`: RLS thêm chiều thứ hai (chỉ số do phòng chủ trì) và bắt buộc `SET LOCAL` trong từng
  giao dịch khi dùng pool `pgx`; ghi chú tách trường nội bộ khỏi danh mục công khai.


## [0.3.0] - 2026-12-18

### Added

- Khung frontend React + TypeScript + Vite, giao diện tối giản theo phong cách shadcn/ui (Tailwind CSS v4):
  - 6 màn hình: Tổng quan, Chỉ số (danh mục + chi tiết có biểu đồ năm gốc/chỉ tiêu), Bản đồ, Nhập liệu,
    Báo cáo, Quản trị; menu và quyền vào trang theo vai trò.
  - Bộ lọc năm học / cấp học / nhóm lưu trên URL, giữ khi chuyển trang.
  - Biểu mẫu nhập liệu kiểm tra ngay khi nhập (tử số ≤ mẫu số, mẫu số > 0, có nguồn).
  - Cấu trúc theo phân hệ (`app`, `routes`, `features`, `entities`, `shared`), sổ đăng ký phân hệ,
    ESLint chặn import chéo giữa các phân hệ.
- Hợp đồng API OpenAPI 3.1 (`backend/api/openapi.yaml`), phục vụ tại `/api/v1/openapi.yaml`;
  frontend sinh kiểu TypeScript từ đó (`npm run gen:api`).
- Server Go phục vụ bản build giao diện (`EDUMETRICS_WEB_DIR`), có CSP riêng cho giao diện,
  cache dài cho tệp có hash, trả 404 JSON cho đường dẫn `/api/` không tồn tại.
- ADR 0003 về frontend; hướng dẫn chạy và mở rộng trong README.

### Changed

- Dockerfile build cả giao diện, ra một ảnh duy nhất.
- CI thêm job frontend: kiểm tra kiểu sinh từ OpenAPI, lint, test, build, `npm audit`.
- Frontend chuyển từ Next.js (dự kiến) sang React SPA do Go phục vụ.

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

[Unreleased]: https://github.com/NexoZegknost/Edu-Metrics/compare/v0.4.0...HEAD
[0.4.0]: https://github.com/NexoZegknost/Edu-Metrics/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/NexoZegknost/Edu-Metrics/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/NexoZegknost/Edu-Metrics/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/NexoZegknost/Edu-Metrics/releases/tag/v0.1.0
