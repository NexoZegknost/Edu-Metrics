# EduMetrics

Hệ thống **giám sát, lưu trữ, thống kê, phân tích và báo cáo** chất lượng giáo dục theo bộ chỉ số.

Phiên bản đầu tiên số hóa *Bộ chỉ số theo dõi, đánh giá chất lượng giáo dục phổ thông tỉnh An Giang
giai đoạn 2026 - 2030* (41 chỉ số, 7 nhóm, xây dựng từ Đề án số 1393/ĐA-UBND ngày 16/4/2026)
và cài đặt phương pháp đánh giá hằng năm của bộ chỉ số.

## Cấu trúc thư mục

```
EduMetrics/
├── backend/                 # Go module (Go 1.24+)
│   ├── cmd/api/             # Điểm chạy máy chủ API
│   └── internal/
│       ├── domain/          # Mô hình miền: chỉ số, nhóm, chiều chỉ số, loại so sánh
│       ├── catalog/         # Nạp và kiểm tra danh mục chỉ số (YAML)
│       ├── analytics/       # Phương pháp đánh giá: hoàn thành chỉ tiêu, tiến bộ, khoảng cách G
│       ├── httpapi/         # API HTTP (net/http) + middleware bảo mật
│       ├── ingestion/       # (khung) Thu thập số liệu từ CSDL ngành, báo cáo, Excel
│       ├── storage/         # (khung) Lưu trữ PostgreSQL
│       ├── reporting/       # (khung) Sinh biểu theo dõi, báo cáo năm
│       └── version/         # Phiên bản phần mềm
├── data/indicators/catalog.yaml   # Danh mục 41 chỉ số (nguồn dữ liệu chuẩn)
├── docs/
│   ├── architecture.md            # Kiến trúc và lộ trình
│   ├── indicator-framework.md     # Tóm tắt bộ chỉ số và các điểm cần làm rõ
│   ├── security.md                # Phương án thiết kế bảo mật
│   └── adr/                       # Ghi nhận quyết định kiến trúc
├── frontend/                # (khung) Dashboard Next.js + ECharts
├── Dockerfile               # Ảnh chạy API (distroless, non-root)
├── CHANGELOG.md
└── CONTRIBUTING.md          # Quy ước commit (Conventional Commits) và phiên bản (SemVer)
```

## Bắt đầu nhanh

```powershell
cd backend
go test ./...
go run ./cmd/api        # http://localhost:8080/api/v1/indicators
```

Hoặc bằng Docker (từ thư mục gốc):

```powershell
docker build -t edumetrics-api .
docker run -p 8080:8080 edumetrics-api
```

API hiện có: `GET /health`, `GET /api/v1/groups`, `GET /api/v1/indicators[?group=A]`, `GET /api/v1/indicators/{code}`.

## Quy trình làm việc

Làm trên máy cục bộ, commit theo [Conventional Commits](https://www.conventionalcommits.org/vi/v1.0.0/),
đánh phiên bản theo [SemVer](https://semver.org/lang/vi/) và push lên GitHub. Chi tiết trong
[CONTRIBUTING.md](CONTRIBUTING.md); lịch sử thay đổi trong [CHANGELOG.md](CHANGELOG.md).
