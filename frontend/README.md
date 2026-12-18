# EduMetrics - Frontend

Giao diện web: React + TypeScript + Vite, phong cách **shadcn/ui** (Tailwind CSS v4), biểu đồ ECharts.
Lý do chọn công nghệ: [`docs/adr/0003-frontend.md`](../docs/adr/0003-frontend.md).

## Chạy khi phát triển

Cần Node.js 22+. Mở hai cửa sổ PowerShell:

```powershell
# Cửa sổ 1: API Go (cổng 8080)
cd backend
go run ./cmd/api
```

```powershell
# Cửa sổ 2: giao diện (cổng 5173, tự chuyển /api sang 8080)
cd frontend
npm install
npm run dev
```

Mở http://localhost:5173.

## Lệnh

| Lệnh | Việc |
|------|------|
| `npm run dev` | Chạy máy chủ phát triển |
| `npm run build` | Kiểm tra kiểu và build ra `dist/` |
| `npm run lint` | ESLint (kể cả quy tắc ranh giới module) |
| `npm run test` | Vitest |
| `npm run gen:api` | Sinh kiểu TypeScript từ `backend/api/openapi.yaml` |

## Cấu trúc

```
src/
├── app/                 # Khung: router, layout, sổ đăng ký phân hệ (modules.ts), kiểm tra quyền
├── routes/              # Route theo tệp (mỏng): quyền + tải dữ liệu + gọi trang
├── features/            # Mỗi màn hình một thư mục
│   ├── overview/        # Tổng quan 7 nhóm chỉ số
│   ├── indicators/      # Danh mục và chi tiết chỉ số
│   ├── map/             # Bản đồ theo xã
│   ├── data-entry/      # Nhập liệu (biểu mẫu + lược đồ kiểm tra)
│   ├── reports/         # Báo cáo
│   └── admin/           # Quản trị
├── entities/indicator/  # Kiểu, truy vấn, bảng chỉ số dùng chung
└── shared/
    ├── api/             # Client có kiểu (schema.gen.ts được sinh tự động, không sửa tay)
    ├── auth/            # Vai trò, ma trận quyền (chỉ để ẩn/hiện; backend mới kiểm tra thật)
    ├── config/          # Bộ lọc toàn cục trên URL (năm học, cấp học, nhóm)
    ├── lib/             # Định dạng số kiểu Việt Nam, tiện ích
    └── ui/              # Component kiểu shadcn/ui
```

Quy tắc phụ thuộc: `routes → features → entities → shared`. Feature không import chéo nhau.

## Cách mở rộng

**Thêm một màn hình**

1. Tạo `src/features/<ten>/` với trang và `index.ts` xuất trang đó.
2. Tạo `src/routes/<duong-dan>.tsx`, dùng `requirePermission(...)` và gọi trang.
3. Thêm một dòng vào `src/app/modules.ts` (nhãn, biểu tượng, quyền), menu tự hiện theo vai trò.

**Thêm component shadcn/ui**: `npx shadcn@latest add <ten>` (cấu hình ở `components.json`, đặt vào `src/shared/ui`).

**Đổi màu, bo góc toàn hệ thống**: sửa biến trong `:root` ở `src/index.css`.

**Thêm hoặc đổi API**: sửa `backend/api/openapi.yaml` → cập nhật handler Go → `npm run gen:api`.

**Bản đồ**: đặt GeoJSON 102 xã, phường, đặc khu tại `public/geo/an-giang-xa.json`.
