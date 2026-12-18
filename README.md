# EduMetrics

Hệ thống **giám sát, lưu trữ, thống kê, phân tích và báo cáo** chất lượng giáo dục theo bộ chỉ số.

Phiên bản đầu tiên số hóa *Bộ chỉ số theo dõi, đánh giá chất lượng giáo dục phổ thông tỉnh An Giang
giai đoạn 2026 - 2030* (41 chỉ số, 7 nhóm, xây dựng từ Đề án số 1393/ĐA-UBND ngày 16/4/2026)
và cài đặt phương pháp đánh giá hằng năm của bộ chỉ số.

## Cấu trúc thư mục

```
EduMetrics/
├── backend/                 # Go module (Go 1.27.5+)
│   ├── cmd/api/             # Điểm chạy máy chủ API
│   ├── internal/
│   │   ├── domain/          # Mô hình miền: chỉ số, nhóm, chiều chỉ số, loại so sánh
│   │   ├── catalog/         # Nạp và kiểm tra danh mục chỉ số (YAML)
│   │   ├── analytics/       # Phương pháp đánh giá: hoàn thành chỉ tiêu, tiến bộ, khoảng cách G
│   │   ├── stats/           # Thống kê mô tả, suy diễn, dự báo (xem docs/statistics.md)
│   │   ├── httpapi/         # API HTTP (net/http) + middleware bảo mật
│   │   ├── ingestion/       # (khung) Thu thập số liệu từ CSDL ngành, báo cáo, Excel
│   │   ├── storage/         # (khung) Lưu trữ PostgreSQL
│   │   ├── reporting/       # (khung) Sinh biểu theo dõi, báo cáo năm
│   │   └── version/         # Phiên bản phần mềm
│   └── api/openapi.yaml     # Hợp đồng API (OpenAPI 3.1) giữa backend và frontend
├── data/indicators/catalog.yaml   # Danh mục 41 chỉ số (nguồn dữ liệu chuẩn)
├── docs/
│   ├── architecture.md            # Kiến trúc và lộ trình
│   ├── indicator-framework.md     # Tóm tắt bộ chỉ số và các điểm cần làm rõ
│   ├── security.md                # Phương án thiết kế bảo mật
│   ├── statistics.md              # Phương pháp thống kê, API và quy ước biểu đồ
│   └── adr/                       # Ghi nhận quyết định kiến trúc
├── frontend/                # Giao diện web: React + Vite + TypeScript, shadcn/ui, ECharts
├── Dockerfile               # Ảnh chạy API (distroless, non-root)
├── CHANGELOG.md
└── CONTRIBUTING.md          # Quy ước commit (Conventional Commits) và phiên bản (SemVer)
```

## Bắt đầu nhanh

Cần cài: [Go 1.27.5+](https://go.dev/dl/), [Node.js 22+](https://nodejs.org/), Git. Docker Desktop là tùy chọn.

**Chạy cả hệ thống (giống môi trường thật):** build giao diện một lần, rồi để server Go phục vụ cả API lẫn giao diện.

```powershell
cd frontend
npm install
npm run build
cd ..\backend
$env:EDUMETRICS_WEB_DIR = "..\frontend\dist"
go run ./cmd/api
```

Mở http://localhost:8080. Muốn dừng thì bấm Ctrl+C.

**Khi phát triển giao diện** (tự tải lại khi sửa code): chạy `go run ./cmd/api` trong `backend`, đồng thời `npm run dev` trong `frontend`, rồi mở http://localhost:5173. Chi tiết trong [frontend/README.md](frontend/README.md).

**Bằng Docker** (từ thư mục gốc, ảnh đã gồm cả giao diện):

```powershell
docker build -t edumetrics .
docker run -p 8080:8080 edumetrics
```

**Kiểm thử:**

```powershell
cd backend; go test ./...
cd ..\frontend; npm run lint; npm run test
```

API hiện có (đặc tả: `backend/api/openapi.yaml`, xem tại `/api/v1/openapi.yaml`): `GET /health`,
`GET /api/v1/catalog/meta`, `GET /api/v1/groups`, `GET /api/v1/indicators[?group=A]`, `GET /api/v1/indicators/{code}`.
Lỗi trả về dạng RFC 9457 (`application/problem+json`).

**Sửa danh mục chỉ số** (`data/indicators/catalog.yaml`): quy ước trường ghi ở đầu tệp, mô hình ở
[ADR 0004](docs/adr/0004-indicator-model.md). Thêm chỉ tiêu năm mới chỉ cần thêm khóa năm vào `targets`.
Sau khi sửa, chạy `cd backend; go test ./internal/catalog/`: mọi lỗi (tên trường sai, mã phân tổ lạ,
giá trị ngoài miền...) được liệt kê một lần. Nếu thay đổi có chủ đích làm đổi bản tóm tắt danh mục,
chạy thêm `go test ./internal/catalog/ -update` và commit `testdata/summary.golden.json`.

## Quy trình làm việc

Làm trên máy cục bộ, commit theo [Conventional Commits](https://www.conventionalcommits.org/vi/v1.0.0/),
đánh phiên bản theo [SemVer](https://semver.org/lang/vi/) và push lên GitHub. Chi tiết trong
[CONTRIBUTING.md](CONTRIBUTING.md); lịch sử thay đổi trong [CHANGELOG.md](CHANGELOG.md).
