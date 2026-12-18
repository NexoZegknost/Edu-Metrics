# Phương án thiết kế bảo mật EduMetrics

- Trạng thái: Đề xuất (v0.2.0), cập nhật v0.4.0
- Phạm vi: ứng dụng web (frontend React SPA do Go phục vụ, backend Go, PostgreSQL), giai đoạn demo và vận hành thật.

## 1. Bối cảnh và căn cứ

| Yếu tố | Ảnh hưởng tới thiết kế |
|--------|------------------------|
| Người dùng là công chức, viên chức ở 3 cấp: Sở, xã/phường/đặc khu, cơ sở giáo dục | Phân quyền theo vai trò **và** theo phạm vi đơn vị |
| Số liệu dùng để báo cáo UBND tỉnh, giao chỉ tiêu | Phải chống sửa trái phép, truy vết được ai nhập, ai duyệt, chốt lúc nào |
| Một số chỉ số chạm dữ liệu cá nhân nhạy cảm: khuyết tật (A6), chuyên cần (A8), kỷ luật (G1), hộ nghèo/DTTS (G4), sức khỏe (G3), học sinh yếu (G5, F5) | Tối thiểu hóa dữ liệu; tách riêng nếu buộc phải lưu cấp học sinh |
| Luật Bảo vệ dữ liệu cá nhân số 91/2025/QH15 và Nghị định 356/2025/NĐ-CP (hiệu lực 01/01/2026) | Mục đích xử lý rõ ràng, hồ sơ đánh giá tác động (DPIA) khi xử lý dữ liệu cá nhân |
| Luật An ninh mạng số 116/2025/QH15 (hiệu lực 01/7/2026), phân loại cấp độ hệ thống thông tin | Lập hồ sơ đề xuất cấp độ cùng bộ phận CNTT của Sở trước khi vận hành thật |

Mục tiêu kỹ thuật: đạt **OWASP ASVS 4.0 mức 2** cho ứng dụng web.

## 2. Phân loại dữ liệu

| Mức | Ví dụ | Nơi được lưu |
|-----|-------|--------------|
| Công khai | Danh mục chỉ số, phương pháp tính, số liệu tổng hợp đã công bố | Mọi môi trường |
| Nội bộ | Số liệu tổng hợp theo trường/xã chưa công bố, chỉ tiêu dự thảo, so sánh vùng | Demo chỉ dùng dữ liệu giả lập; thật: máy chủ Sở / cloud trong nước |
| Nhạy cảm | Bất kỳ dữ liệu cấp học sinh hoặc giáo viên định danh được | **Không lưu ở giai đoạn 1.** Nếu cần (cảnh báo sớm F5), lưu ở phân hệ riêng, mã hóa, chỉ trên hạ tầng trong nước |

**Nguyên tắc tối thiểu hóa:** EduMetrics lưu **tử số và mẫu số đã tổng hợp theo đơn vị** (trường, xã), đủ để tính mọi chỉ số và bình quân gia quyền. Danh sách học sinh cụ thể vẫn nằm ở CSDL ngành, EduMetrics không sao chép.

## 3. Định danh và xác thực

- **Giai đoạn 1:** tài khoản do quản trị cấp, không tự đăng ký.
  - Mật khẩu băm bằng **Argon2id**, tối thiểu 12 ký tự, kiểm tra danh sách mật khẩu đã lộ.
  - **Bắt buộc MFA (TOTP)** với tài khoản cấp Sở và quản trị; khuyến nghị với cấp xã, trường.
  - Khóa tạm sau nhiều lần sai, giới hạn tần suất đăng nhập theo tài khoản và IP.
  - Kích hoạt / đặt lại mật khẩu bằng liên kết một lần, hết hạn sau 30 phút.
- **Giai đoạn sau:** tích hợp SSO qua **OpenID Connect** nếu tỉnh có hệ thống định danh dùng chung; backend thiết kế sẵn lớp xác thực tách rời để thay nguồn định danh.
- **Phiên làm việc:** cookie phiên phía máy chủ, cờ `HttpOnly`, `Secure`, `SameSite=Lax`. Không lưu token trong `localStorage`. Phiên hết hạn sau 30 phút không thao tác, tối đa 8 giờ. Đổi mã phiên sau đăng nhập. Có chống CSRF (token đồng bộ hoặc kiểm tra Origin).

## 4. Phân quyền: vai trò × phạm vi đơn vị

Cây đơn vị: **Tỉnh (Sở) → Xã/phường/đặc khu → Cơ sở giáo dục**. Mỗi người dùng gắn với một đơn vị. Họ chỉ thấy và thao tác trên đơn vị đó cùng các đơn vị con.

| Vai trò | Phạm vi | Xem | Nhập liệu | Duyệt / chốt | Quản trị |
|---------|---------|-----|-----------|--------------|----------|
| Quản trị hệ thống | Toàn hệ thống | Nhật ký, cấu hình | – | – | Tài khoản, vai trò, danh mục đơn vị |
| Lãnh đạo Sở | Toàn tỉnh | Tất cả | – | Chốt số liệu năm, phê duyệt báo cáo | – |
| Chuyên viên phòng thuộc Sở (GDPT, KHTC, TCCB, QLCL-CNTT, GDNN-GDTX) | Toàn tỉnh, **chỉ các chỉ số mình chủ trì** | Tất cả | Số liệu cấp tỉnh, số so sánh ĐBSCL/cả nước | Duyệt số liệu xã, trường thuộc chỉ số mình chủ trì | Danh mục chỉ số (đề xuất) |
| Cán bộ cấp xã | Xã mình và các trường trên địa bàn | Xã, trường thuộc xã | Số liệu cấp xã | Duyệt số liệu trường | – |
| Hiệu trưởng | Trường mình | Trường mình | – | Ký xác nhận số liệu trường | – |
| Người nhập liệu tại trường | Trường mình | Trường mình | Số liệu trường | – | – |
| Người xem (lãnh đạo UBND, thanh tra) | Theo giao | Chỉ xem báo cáo đã chốt | – | – | – |

Cách thực thi:
1. **Backend Go** kiểm tra quyền ở mọi API (mặc định từ chối). Bộ lọc phạm vi đơn vị được gắn vào mọi truy vấn.
2. **PostgreSQL Row-Level Security** là lớp bảo vệ thứ hai. Chính sách RLS chỉ trả về dòng thuộc nhánh đơn vị của người dùng. Vì vậy dù code quên lọc thì cũng không lộ dữ liệu xã, trường khác.
   - **Hai chiều phạm vi.** Ngoài cây đơn vị (`app.user_unit_path`), chuyên viên phòng thuộc Sở còn bị giới hạn theo **chỉ số mình chủ trì**. Biến phiên thứ hai `app.user_lead_unit` (mã phòng, vd `GDPT`); chính sách ghi (`INSERT`/`UPDATE`) trên `observation`, `target`, `benchmark` yêu cầu chỉ số có phòng đó trong `lead_units`. Quyền xem vẫn theo cây đơn vị. Tầng ứng dụng kiểm tra cùng quy tắc trước khi ghi.
   - **Đặt biến phiên bằng `SET LOCAL` trong từng giao dịch.** Với pool kết nối `pgx`, một kết nối được dùng lại cho nhiều request; `SET` thường sẽ để lại phạm vi của request trước. Mọi truy vấn có RLS chạy trong giao dịch mở bằng hàm dùng chung: `BEGIN; SET LOCAL app.user_unit_path = $1; SET LOCAL app.user_lead_unit = $2; ...; COMMIT`. Chính sách RLS coi biến rỗng là **không có quyền** (không phải toàn quyền). Có test tích hợp chạy hai request liên tiếp trên cùng kết nối với hai phạm vi khác nhau.
3. **Tách người nhập và người duyệt:** một người không tự duyệt số liệu mình nhập.

## 5. Toàn vẹn số liệu và truy vết

- **Vòng đời số liệu:** `Nháp → Đã nộp → Đã duyệt → Đã chốt`. Số liệu đã chốt chỉ sửa được khi lãnh đạo Sở mở lại, có ghi lý do.
- **Không ghi đè.** Mỗi lần sửa tạo phiên bản mới (lưu ai sửa, lúc nào, nguồn số liệu, thời điểm chốt). Báo cáo luôn tham chiếu đúng phiên bản đã chốt.
- **Nhật ký kiểm toán chỉ được ghi thêm**, gồm đăng nhập, thay đổi quyền, nhập/sửa/duyệt/chốt, xuất báo cáo. Mỗi bản ghi lưu người dùng, đơn vị, IP, thời gian, giá trị trước và sau. Bản ghi được nối chuỗi băm SHA-256 để phát hiện sửa xóa. Tài khoản ứng dụng không có quyền `UPDATE`/`DELETE` trên bảng nhật ký.
- Kiểm tra hợp lệ khi nhập: tử số ≤ mẫu số, tỷ lệ trong 0-100, so với năm trước lệch bất thường thì cảnh báo. Điều này phục vụ nguyên tắc "kiểm tra độc lập kết quả tự đánh giá" của bộ chỉ số.

## 6. Nhập tệp (Excel, CSV)

- Chỉ nhận `.xlsx` và `.csv`, từ chối `.xlsm` và tệp có macro. Kiểm tra cả phần mở rộng và nội dung thực.
- Giới hạn kích thước (ví dụ 10 MB), số dòng, tỷ lệ nén (chống zip bomb). Thời gian xử lý có giới hạn.
- Không thực thi công thức. Chỉ đọc giá trị, ánh xạ theo mẫu biểu cố định, báo lỗi theo dòng.
- **Khi xuất Excel/CSV, chống chèn công thức:** ô bắt đầu bằng `= + - @` được thêm tiền tố `'`.
- Tệp gốc lưu ở kho riêng, không phục vụ trực tiếp qua web, đặt tên bằng UUID.

## 7. Ứng dụng web và API

- **Truy vấn:** chỉ dùng truy vấn tham số hóa (`pgx` + `sqlc`), không ghép chuỗi SQL.
- **Dữ liệu vào:** kiểm tra theo lược đồ, giới hạn kích thước thân request (đã có: 1 MB).
- **Header bảo mật (đã có ở v0.2.0):** CSP, `X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy`, HSTS, `Cache-Control: no-store`.
- **CORS:** chỉ cho phép đúng tên miền frontend.
- **Giới hạn tần suất:** áp theo người dùng/IP, chặt hơn ở đăng nhập và xuất báo cáo.
- **Thời gian chờ:** đặt cho máy chủ HTTP (đã có); có `context` timeout cho truy vấn CSDL.
- **Thông báo lỗi** không lộ chi tiết nội bộ; mọi lỗi trả cùng một dạng RFC 9457 `application/problem+json`, kể cả khi panic (đã có ở v0.4.0). Bắt panic và ghi log.
- **Truy vết request:** mỗi phản hồi có `X-Request-ID` (nhận từ proxy nếu hợp lệ, không thì sinh mới); log truy cập một dòng mỗi request, không ghi query string (đã có ở v0.4.0).
- **Cache:** mặc định `no-store`; riêng tài nguyên danh mục công khai dùng `ETag` + `no-cache`.
- **Ghi chú danh mục:** trường `notes` của chỉ số đang công khai qua API vì danh mục ở mức Công khai. Khi có chỉ tiêu dự thảo hay ghi chú mức Nội bộ (§2), tách thành trường riêng chỉ trả cho người dùng đã đăng nhập có quyền.
- **Frontend (React SPA):** bản build do chính server Go phục vụ, cùng nguồn với API, nên dùng được cookie `SameSite` và không cần mở CORS. CSP riêng cho giao diện: script chỉ `'self'`; style cho phép `'unsafe-inline'` vì tooltip ECharts (đã có ở v0.3.0). Phân quyền trên giao diện chỉ để ẩn/hiện; quyền thật kiểm tra ở backend. Không nhúng bí mật vào mã phía trình duyệt. Phụ thuộc npm được quét lỗ hổng (`npm audit` trong CI).

## 8. Mã hóa và quản lý bí mật

- **Đường truyền:** TLS 1.2+ ở mọi chặng: trình duyệt → web, web → API, API → PostgreSQL (`sslmode=verify-full`).
- **Lưu trữ:** mã hóa ổ đĩa/volume CSDL và bản sao lưu. Nếu sau này có trường nhạy cảm cấp cá nhân, mã hóa thêm ở mức cột.
- **Bí mật** (chuỗi kết nối CSDL, khóa phiên, khóa TOTP):
  - truyền qua biến môi trường hoặc kho bí mật của nền tảng;
  - **không bao giờ commit** vào repo (`.env` đã có trong `.gitignore`);
  - xoay vòng định kỳ và ngay khi nghi lộ.

## 9. Hạ tầng và triển khai

- **Container:** ảnh `distroless`, chạy bằng user không phải root, không có shell (đã có Dockerfile). Hệ thống tệp chỉ đọc khi chạy.
- **Tài khoản CSDL theo nguyên tắc quyền tối thiểu:**
  - `edumetrics_migrator`: được DDL, chỉ dùng khi chạy migration;
  - `edumetrics_app`: chỉ được DML, có RLS;
  - `edumetrics_report`: chỉ đọc.
- **Mạng:** CSDL không mở ra Internet ở môi trường thật; chỉ API được kết nối tới.

| Môi trường | Hạ tầng | Dữ liệu được phép |
|------------|---------|-------------------|
| Phát triển | Máy cá nhân, Docker | Dữ liệu giả lập |
| Demo | Render (Go) + Neon (Postgres) | **Chỉ dữ liệu giả lập hoặc số liệu tổng hợp đã công khai.** Bật TLS, giới hạn IP nếu có thể |
| Vận hành thật | Máy chủ Sở hoặc cloud trong nước (Viettel, VNPT, FPT) | Dữ liệu thật, sau khi được duyệt cấp độ an toàn hệ thống thông tin |

## 10. Chuỗi cung ứng phần mềm

- **CI:** `go vet`, `go test -race`, `govulncheck` (ghim phiên bản) mỗi lần push; build Docker.
- **Một toolchain:** dòng `go` trong `backend/go.mod` là nguồn duy nhất; ảnh build dùng đúng bản vá đó (`golang:X.Y.Z-alpine`) và CI kiểm tra hai nơi khớp nhau, để bản kiểm thử và bản phát hành cùng trình biên dịch.
- **Action ghim theo SHA** (kèm chú thích tag); **Dependabot** hằng tuần cho Go modules, npm, GitHub Actions và ảnh Docker (đã có ở v0.4.0).
- **Sắp thêm:** quét ảnh container (Trivy).
- **Nhánh `main`:**
  - bật bảo vệ nhánh: bắt buộc CI xanh, cấm force-push;
  - tag phát hành có chú thích theo SemVer.

## 11. Giám sát, sao lưu, ứng phó sự cố

- **Log:** dạng JSON có cấu trúc (đã có), không ghi mật khẩu, token hay dữ liệu cá nhân.
- **Cảnh báo** khi đăng nhập sai hàng loạt, thay đổi quyền, chốt/mở lại số liệu, lỗi 5xx tăng đột biến.
- **Sao lưu:**
  - hằng ngày, có khôi phục theo thời điểm (PITR);
  - lưu ít nhất 30 ngày, có bản sao ngoài site;
  - mỗi quý diễn tập khôi phục.
- **Mục tiêu khôi phục:** RPO ≤ 24 giờ, RTO ≤ 8 giờ (đề xuất, chờ Sở chốt).
- **Quy trình xử lý sự cố:** phát hiện → cô lập → đánh giá dữ liệu bị ảnh hưởng → thông báo theo quy định → khắc phục → rút kinh nghiệm.

## 12. Lộ trình triển khai bảo mật

| Phiên bản | Hạng mục |
|-----------|----------|
| v0.2.0 | Header bảo mật, giới hạn request, timeout, bắt panic, ảnh distroless non-root, CI có govulncheck |
| v0.3.0 | CSP riêng cho giao diện, `npm audit` trong CI |
| v0.4.0 (hiện tại) | Lỗi RFC 9457, request ID, log truy cập; toolchain thống nhất, ghim action, Dependabot |
| Kế tiếp | Lược đồ CSDL có cây đơn vị, RLS hai chiều (đơn vị × chỉ số chủ trì) với `SET LOCAL`, tài khoản CSDL tách quyền, nhật ký kiểm toán |
| Sau đó | Đăng nhập (Argon2id, TOTP), phiên cookie, CSRF, RBAC × phạm vi, giới hạn tần suất |
| Sau đó | Quy trình nhập → duyệt → chốt, nhập Excel an toàn, xuất chống chèn công thức |
| Trước v1.0.0 | Hồ sơ cấp độ hệ thống thông tin, DPIA (nếu xử lý dữ liệu cá nhân), kiểm thử xâm nhập, diễn tập sao lưu |

## 13. Việc cần người dùng / Sở quyết định

1. Có đưa dữ liệu cấp học sinh vào EduMetrics hay chỉ dùng số tổng hợp theo trường. Đề xuất chỉ dùng số tổng hợp.
2. Tỉnh có hệ thống định danh dùng chung (SSO) cho công chức hay không.
3. Đơn vị vận hành thật: máy chủ Sở hay nhà cung cấp cloud trong nước nào.
4. Chốt RPO/RTO và thời hạn lưu nhật ký.
