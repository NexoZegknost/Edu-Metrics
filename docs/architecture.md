# Kiến trúc EduMetrics

## 1. Mục tiêu

Theo bộ chỉ số, hệ thống phục vụ năm mục tiêu: (a) xác định thực trạng và mức thực hiện chỉ tiêu Đề án;
(b) đo mức tiến bộ qua từng năm học; (c) so sánh khách quan với ĐBSCL và cả nước; (d) nhận diện cấp học,
địa bàn, nhóm học sinh còn hạn chế; (e) làm căn cứ lập kế hoạch, giao chỉ tiêu và báo cáo hằng năm.

## 2. Các phân hệ

```
 Nguồn số liệu                Phân hệ EduMetrics                         Đầu ra
┌──────────────────┐   ┌──────────────┐   ┌───────────┐   ┌───────────┐   ┌──────────────────────┐
│ CSDL ngành       │──▶│ ingestion    │──▶│ storage   │──▶│ analytics │──▶│ reporting            │
│ Báo cáo tổng kết │   │ (thu thập,   │   │ (năm học, │   │ (4 nội    │   │ Phụ lục I-III,       │
│ Kết quả thi TN   │   │  chuẩn hóa,  │   │  cấp độ,  │   │  dung     │   │ báo cáo UBND tỉnh,   │
│ Số liệu Bộ/vùng  │   │  kiểm tra)   │   │  nguồn)   │   │  đánh giá)│   │ dashboard (frontend) │
└──────────────────┘   └──────────────┘   └───────────┘   └───────────┘   └──────────────────────┘
                                 ▲
                         catalog (41 chỉ số, YAML)
```

| Phân hệ     | Trạng thái        | Trách nhiệm |
|-------------|-------------------|-------------|
| `catalog`   | Có                | Danh mục chỉ số → thành phần → phân tổ, chỉ tiêu theo năm, đơn vị tính; kiểm tra chặt khi nạp (ADR 0004) |
| `analytics` | Có (lõi)          | Tỷ lệ, bình quân gia quyền, mức hoàn thành, tiến bộ, khoảng cách G theo ngưỡng của đơn vị, tỷ lệ đạt; không trả Inf/NaN |
| `httpapi`   | Có (tối thiểu)    | Tra cứu danh mục (ETag); lỗi RFC 9457; request ID, log truy cập, middleware bảo mật |
| `ingestion` | Khung             | Nhập Excel/CSV, biểu mẫu; ghi nguồn, thời điểm chốt số liệu |
| `storage`   | Khung             | PostgreSQL: giá trị chỉ số theo năm học × cấp độ × cấp học × phân tổ |
| `reporting` | Khung             | Biểu đánh giá hằng năm, bảng so sánh, xuất Word/Excel |
| `frontend`  | Có (khung chạy được) | SPA React + Vite, giao diện shadcn/ui; xem `frontend/README.md` |

Công nghệ: Go + PostgreSQL ở backend, React + Vite + shadcn/ui + ECharts ở frontend (một ảnh Docker, Go phục vụ cả API lẫn giao diện; xem ADR 0002, 0003). Bảo mật: `docs/security.md`.

## 3. Mô hình dữ liệu (ADR 0004)

Chỉ số → thành phần (chiều, đơn vị tính, phân tổ, có/không có chỉ tiêu) → phân tổ mã chuẩn → giá trị
theo năm. Danh mục hiện nằm ở `data/indicators/catalog.yaml`; lược đồ PostgreSQL dự kiến đi theo đúng mô hình đó:

- `indicator` (mã A1..G5, nhóm, phiên bản danh mục) và `indicator_component` (indicator, component,
  chiều, đơn vị tính, loại so sánh, monitor_only)
- `breakdown` (mã TOTAL, TH, THCS, THPT, L1, TOAN... và nhãn)
- `school_year` (2025-2026 là năm gốc ... 2029-2030)
- `unit` (cấp độ: tỉnh / xã, phường, đặc khu / cơ sở giáo dục; thuộc tính địa bàn: đô thị, nông thôn,
  biên giới, vùng đồng bào Khmer, đặc khu); cây phân cấp tỉnh → xã → trường lưu bằng `ltree`
  (hoặc closure table), là cơ sở cho phân quyền theo phạm vi và Row-Level Security
- `observation` (indicator, component, school_year, unit, breakdown, numerator, denominator,
  value, source, cutoff_date, verified)
- `target` (indicator, component, year, breakdown, value, text) — chỉ tiêu 2027-2030 (Phụ lục II)
- `benchmark` (indicator, component, school_year, scope = ĐBSCL | cả nước, breakdown, numerator, denominator, value, source)

Lưu cả tử số và mẫu số để tính bình quân gia quyền và quy đổi địa giới sau hợp nhất.

Hiệu năng: chỉ mục `observation (indicator, component, school_year, unit)`; chỉ mục GiST trên đường dẫn
`ltree` của đơn vị để RLS và tổng hợp theo nhánh không quét toàn bảng; cân nhắc materialized view cho
số tổng hợp theo năm.

## 4. Nguyên tắc từ bộ chỉ số được cài đặt thành quy tắc

- Không chấm điểm, không quy đổi điểm tổng hợp; kết quả chung = tỷ lệ chỉ số đạt chỉ tiêu.
- Chỉ chỉ số có chỉ tiêu mới tính đạt / chưa đạt.
- Chỉ số nghịch (A2, G1) tính ngược mức hoàn thành và đổi dấu khoảng cách.
- |G| ≤ ngưỡng của đơn vị tính là tương đương (tỷ lệ %: 0,5 điểm %), khai báo trong `units` của danh mục.
- Đánh giá theo từng thành phần: thành phần nghịch (vd "tỷ lệ chưa đạt" của B2-B4, D3) tính theo chiều của nó.
- Bình quân vùng, cả nước tính gia quyền; ô so sánh để trống khi chưa có nguồn chính thức.
- Phân tích riêng từng cấp học; không dùng kết quả để xếp hạng thi đua cơ sở giáo dục.

## 5. Lộ trình

- **v0.1.0** — Khung dự án, danh mục 41 chỉ số, lõi phương pháp đánh giá, API tra cứu (Python).
- **v0.2.0** — Chuyển backend sang Go, Dockerfile, phương án bảo mật.
- **v0.3.0** — Khung frontend (6 màn hình), hợp đồng OpenAPI, Go phục vụ bản build giao diện.
- **v0.4.0** — Mô hình chỉ số mới (thành phần, phân tổ chuẩn, chỉ tiêu theo năm), lỗi API chuẩn RFC 9457,
  sửa các điểm của báo cáo đánh giá v0.2.0.
- **Kế tiếp (thứ tự dự kiến):**
  1. Lưu trữ PostgreSQL theo ADR 0004 (migration, cây đơn vị, RLS, nhật ký kiểm toán).
  2. Đăng nhập, phân quyền vai trò × phạm vi đơn vị × chỉ số chủ trì.
  3. Nhập số liệu năm gốc từ Excel, quy trình nhập → duyệt → chốt.
  4. Biểu đánh giá hằng năm, so sánh ĐBSCL/cả nước, bản đồ theo xã, xuất báo cáo.
- **v1.0.0** — Vận hành báo cáo năm học 2026 - 2027.
