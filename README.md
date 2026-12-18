# EduMetrics

Hệ thống **giám sát, lưu trữ, thống kê, phân tích và báo cáo** chất lượng giáo dục theo bộ chỉ số.

Phiên bản đầu tiên số hóa *Bộ chỉ số theo dõi, đánh giá chất lượng giáo dục phổ thông tỉnh An Giang
giai đoạn 2026 - 2030* (41 chỉ số, 7 nhóm, xây dựng từ Đề án số 1393/ĐA-UBND ngày 16/4/2026)
và cài đặt phương pháp đánh giá hằng năm của bộ chỉ số.

## Cấu trúc thư mục

```
EduMetrics/
├── backend/                 # Python package `edumetrics`
│   ├── src/edumetrics/
│   │   ├── domain/          # Mô hình miền: chỉ số, nhóm, chiều chỉ số, loại so sánh
│   │   ├── catalog/         # Nạp và kiểm tra danh mục chỉ số (YAML)
│   │   ├── analytics/       # Phương pháp đánh giá: hoàn thành chỉ tiêu, tiến bộ, khoảng cách G
│   │   ├── ingestion/       # (khung) Thu thập số liệu từ CSDL ngành, báo cáo, Excel
│   │   ├── storage/         # (khung) Lưu trữ giá trị chỉ số theo năm học, cấp độ, cấp học
│   │   ├── reporting/       # (khung) Sinh biểu theo dõi, báo cáo năm
│   │   └── api/             # API FastAPI tối thiểu (danh mục chỉ số)
│   └── tests/
├── data/indicators/catalog.yaml   # Danh mục 41 chỉ số (nguồn dữ liệu chuẩn)
├── docs/
│   ├── architecture.md            # Kiến trúc và lộ trình
│   ├── indicator-framework.md     # Tóm tắt bộ chỉ số và các điểm cần làm rõ
│   └── adr/                       # Ghi nhận quyết định kiến trúc
├── frontend/                # (khung) Dashboard
├── CHANGELOG.md
└── CONTRIBUTING.md          # Quy ước commit (Conventional Commits) và phiên bản (SemVer)
```

## Bắt đầu nhanh

```powershell
cd backend
python -m venv .venv
.\.venv\Scripts\Activate.ps1
pip install -e ".[dev,api]"
pytest
uvicorn edumetrics.api.main:app --reload   # http://127.0.0.1:8000/docs
```

## Quy trình làm việc

Làm trên máy cục bộ, commit theo [Conventional Commits](https://www.conventionalcommits.org/vi/v1.0.0/),
đánh phiên bản theo [SemVer](https://semver.org/lang/vi/) và push lên GitHub. Chi tiết trong
[CONTRIBUTING.md](CONTRIBUTING.md); lịch sử thay đổi trong [CHANGELOG.md](CHANGELOG.md).
