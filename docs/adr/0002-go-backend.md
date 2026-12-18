# ADR 0002: Backend Go + PostgreSQL, ứng dụng web

- Trạng thái: Chấp nhận
- Ngày: 2026-12-18
- Thay thế: [ADR 0001](0001-tech-stack.md)

## Bối cảnh

Người dùng chốt: làm ứng dụng web trước (không làm desktop), backend viết bằng Go, CSDL PostgreSQL,
không dùng Python. Giai đoạn demo chạy trên hạ tầng miễn phí; khi vận hành thật đặt trên máy chủ của Sở
hoặc cloud trong nước.

## Quyết định

- **Backend:** Go (phiên bản theo dòng `go` của go.mod, hiện 1.27.5), thư viện chuẩn `net/http` (định tuyến theo mẫu của Go 1.22+), `log/slog`.
  Thêm thư viện ngoài khi thật cần: `gopkg.in/yaml.v3` (danh mục), dự kiến `pgx` + `sqlc` (truy vấn
  tham số hóa, sinh mã từ SQL), `golang-migrate` (migration).
- **CSDL:** PostgreSQL, dùng Row-Level Security cho phân quyền theo đơn vị.
- **Frontend:** xem [ADR 0003](0003-frontend.md) (React + Vite SPA do chính server Go phục vụ).
- **Đóng gói:** Docker đa tầng, ảnh chạy `distroless` non-root.
- **Demo:** Render (Go) + Neon (Postgres), chỉ với dữ liệu giả lập hoặc số liệu công khai.
- **Vận hành thật:** máy chủ Sở hoặc cloud trong nước (Viettel, VNPT, FPT).
- **Danh mục chỉ số:** giữ nguyên `data/indicators/catalog.yaml`, đọc lúc khởi động
  (đường dẫn qua biến `EDUMETRICS_CATALOG`).

## Hệ quả

- Một tệp nhị phân tĩnh, khởi động nhanh, ít phụ thuộc, dễ triển khai trên hạ tầng nhỏ.
- Các phép tính thống kê viết tay trong `internal/analytics` (đủ cho phương pháp của bộ chỉ số);
  nếu sau này cần phân tích nặng sẽ cân nhắc đẩy xuống SQL.
- Mã Python v0.1.0 bị gỡ bỏ; API đổi đường dẫn sang `/api/v1/...` (thay đổi không tương thích).
