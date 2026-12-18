# Quy ước đóng góp

## 1. Quy trình

1. Làm việc trên máy cục bộ, trong thư mục dự án.
2. Thay đổi nhỏ, mỗi commit một ý.
3. Chạy kiểm tra trước khi commit: `cd backend && gofmt -l . && go vet ./... && go test ./...`.
4. Commit theo Conventional Commits, push lên `origin`.
5. Khi phát hành: cập nhật `CHANGELOG.md`, nâng phiên bản, gắn tag `vX.Y.Z`, push kèm tag.

## 2. Thông điệp commit (Conventional Commits 1.0.0)

```
<type>(<scope>): <mô tả ngắn, thể mệnh lệnh, không chấm cuối>

[thân: giải thích vì sao, nếu cần]

[footer: BREAKING CHANGE: ..., Refs: #...]
```

| type       | Dùng khi                                   | Ảnh hưởng phiên bản |
|------------|--------------------------------------------|---------------------|
| `feat`     | Thêm tính năng                              | MINOR               |
| `fix`      | Sửa lỗi                                     | PATCH               |
| `docs`     | Chỉ thay đổi tài liệu                       | -                   |
| `refactor` | Tái cấu trúc, không đổi hành vi             | -                   |
| `perf`     | Cải thiện hiệu năng                         | PATCH               |
| `test`     | Thêm, sửa kiểm thử                          | -                   |
| `build`    | Hệ thống build, phụ thuộc                   | -                   |
| `ci`       | Cấu hình CI                                 | -                   |
| `chore`    | Việc lặt vặt (cấu hình repo, phát hành)     | -                   |

Thay đổi danh mục chỉ số (`data/indicators`) dùng scope `catalog`: thêm chỉ số là `feat(catalog)`,
sửa số liệu hay mô tả sai là `fix(catalog)`.

`!` sau type/scope hoặc footer `BREAKING CHANGE:` → nâng MAJOR.

Scope gợi ý: `backend`, `catalog`, `analytics`, `domain`, `api`, `security`, `ingestion`, `storage`, `reporting`, `frontend`, `release`.

Ví dụ:

```
feat(analytics): add quality gap index against regional average
fix(catalog): correct comparability type of G3
chore(release): v0.2.0
```

## 3. Phiên bản (SemVer 2.0.0)

- Định dạng `MAJOR.MINOR.PATCH`; giai đoạn `0.y.z` là phát triển ban đầu, API chưa ổn định.
- Nguồn phiên bản: `backend/internal/version/version.go` (biến `Version`); khi build Docker có thể ghi đè bằng `--build-arg VERSION=`.
- Tag Git có dạng `vX.Y.Z`, tag có chú thích: `git tag -a v0.2.0 -m "v0.2.0"`.
- `CHANGELOG.md` theo [Keep a Changelog](https://keepachangelog.com/vi/1.1.0/): ghi vào mục
  `[Unreleased]`, khi phát hành đổi thành `[X.Y.Z] - YYYY-MM-DD`.

Danh mục chỉ số có phiên bản riêng (`meta.catalog_version` trong `catalog.yaml`, dạng `NĂM.SỐ`) để
truy vết theo văn bản nguồn, độc lập với phiên bản phần mềm.

## 4. Nhánh

- `main`: luôn chạy được, chỉ nhận commit đã qua kiểm thử.
- Nhánh tính năng: `feat/<tên>`, `fix/<tên>`, `docs/<tên>`; gộp về `main` khi xong.
