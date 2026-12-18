# ADR 0001: Lựa chọn công nghệ ban đầu

- Trạng thái: Thay thế bởi [ADR 0002](0002-go-backend.md)
- Ngày: 2026-12-18

## Bối cảnh

Hệ thống chủ yếu xử lý số liệu thống kê (tỷ lệ, bình quân gia quyền, so sánh theo năm và địa bàn),
nhập từ Excel/báo cáo của ngành và xuất biểu báo cáo. Người duy trì danh mục chỉ số là cán bộ chuyên môn,
không phải lập trình viên.

## Quyết định

- **Backend:** Python 3.11+, FastAPI. Python mạnh về xử lý dữ liệu (pandas, openpyxl, python-docx khi cần).
- **Lưu trữ:** PostgreSQL (dữ liệu quan hệ, truy vấn tổng hợp theo năm học, địa bàn, cấp học).
- **Danh mục chỉ số:** tệp YAML trong `data/indicators/`, có thể đọc và sửa trực tiếp, quản lý phiên bản bằng Git.
- **Frontend:** React + TypeScript (Vite).
- **Kiểm thử, chất lượng mã:** pytest, ruff; CI bằng GitHub Actions.

## Hệ quả

- Danh mục chỉ số tách khỏi mã, thay đổi chỉ số không cần sửa code.
- Có thể thay đổi lựa chọn frontend hoặc CSDL trước v0.2.0 mà không ảnh hưởng lõi `catalog`/`analytics`.
