# EduMetrics - Frontend

Giao diện bảng điều hành (dashboard) và báo cáo. Chưa khởi tạo mã nguồn.

Dự kiến (xem `docs/adr/0002-go-backend.md`):

- Next.js (React + TypeScript), biểu đồ bằng Apache ECharts cho bảng điều hành toàn tỉnh (Phụ lục III).
- Gọi API Go qua cùng tên miền (reverse proxy) để dùng cookie phiên `SameSite` (xem `docs/security.md`).
- Các màn hình: tổng quan 7 nhóm chỉ số; chi tiết chỉ số (năm gốc, chỉ tiêu, xu hướng, so sánh ĐBSCL/cả nước);
  lọc theo cấp độ (toàn tỉnh / xã, phường, đặc khu / cơ sở giáo dục) và cấp học; xuất biểu báo cáo.
