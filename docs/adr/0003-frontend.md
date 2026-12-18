# ADR 0003: Frontend React SPA, phong cách shadcn/ui

- Trạng thái: Chấp nhận
- Ngày: 2026-12-18

## Bối cảnh

Ứng dụng nội bộ cho công chức, bắt buộc đăng nhập, không cần SEO. Người dùng yêu cầu giao diện
**đơn giản, theo phong cách shadcn/ui**, hệ thống **dễ mở rộng và dễ chỉnh sửa**.

## Quyết định

| Hạng mục | Lựa chọn | Lý do |
|----------|----------|-------|
| Khung | React + TypeScript, build bằng Vite (SPA) | Gọn, build nhanh; Go phục vụ bản build nên chỉ một dịch vụ, một ảnh Docker |
| Giao diện | shadcn/ui + Tailwind CSS v4 | Component nằm trong repo (`src/shared/ui`), sửa trực tiếp được; đổi màu toàn hệ thống ở `src/index.css` |
| Điều hướng | TanStack Router, định tuyến theo tệp, tự tách code theo trang | Kiểu an toàn cho đường dẫn và tham số URL; bộ lọc lưu trên URL |
| Dữ liệu | TanStack Query + `openapi-fetch` | Cache, tải trước khi rê chuột; kiểu sinh từ `backend/api/openapi.yaml` |
| Bảng | TanStack Table v9 | Headless, khớp kiểu shadcn |
| Biểu đồ, bản đồ | Apache ECharts (chỉ nạp phần dùng tới) | Có bản đồ GeoJSON theo xã |
| Biểu mẫu | React Hook Form + Zod | Một lược đồ kiểm tra dùng chung cho biểu mẫu và tệp Excel |

## Cấu trúc để dễ mở rộng

```
src/
  app/        khung ứng dụng: router, layout, sổ đăng ký phân hệ (modules.ts), kiểm tra quyền
  routes/     route mỏng theo tệp: chỉ khai báo quyền, tải dữ liệu, gọi trang
  features/   mỗi màn hình một thư mục (overview, indicators, map, data-entry, reports, admin)
  entities/   thực thể nghiệp vụ dùng chung (indicator: kiểu, truy vấn, bảng)
  shared/     hạ tầng dùng chung: api, auth, config, lib, ui (component shadcn)
```

Quy tắc phụ thuộc: `routes → features → entities → shared`. Feature không import chéo nhau
(ESLint chặn); phần dùng chung đưa xuống `entities/` hoặc `shared/`.

## Hệ quả

- Thêm màn hình: tạo thư mục feature, một tệp route, một dòng trong `app/modules.ts`.
- Đổi API: sửa `openapi.yaml`, chạy `npm run gen:api`; chỗ nào lệch kiểu thì `tsc` báo.
- Bundle ECharts lớn (~200 KB gzip) nhưng tách chunk riêng, chỉ tải ở trang có biểu đồ.
