# ADR 0004: Mô hình chỉ số: thành phần, phân tổ chuẩn, chỉ tiêu theo năm

- Trạng thái: Chấp nhận (v0.4.0)
- Ngày: 2026-12-18
- Liên quan: báo cáo đánh giá v0.2.0 (mục H1-H4, M1, M2), ADR 0002, `docs/architecture.md` §3

## Bối cảnh

Mô hình ở v0.2.0 gắn một chiều (thuận/nghịch) và một đơn vị tính (`meta.unit: percent`) cho cả chỉ số,
lưu giá trị dạng `{phân_tổ: số}` với khóa tự do, và chỉ có trường `target_2027`. Khi đối chiếu với 41
chỉ số thật thì không đủ:

- Nhiều chỉ số có nhiều thành phần khác chiều: B2, B3, B4, D3 "kèm tỷ lệ chưa đạt" là thành phần
  **nghịch** trong chỉ số **thuận**; D1 có "tỷ lệ trên chuẩn"; D6, G3 có phần (a), (b) khác loại so sánh.
- Khác đơn vị: B8 có điểm thi quy về chỉ số so với cả nước, ngưỡng 0,5 điểm % không áp dụng được.
- Khóa phân tổ lẫn lộn (`total`, `"Lớp 1"`, `chua_dat`, `tren_chuan`...), năm gốc và chỉ tiêu khác khóa
  nên không so được (D1, D4, E2), và không có gì kiểm tra.
- Giai đoạn 2026-2030 cần chỉ tiêu từng năm; thêm năm 2028 phải sửa struct Go, YAML, API, frontend.

Lược đồ PostgreSQL sắp dựng sẽ đi theo mô hình này, nên phải sửa trước.

## Quyết định

Bốn tầng, khai báo hết trong `data/indicators/catalog.yaml`:

```
Chỉ số (A1..G5)            nhóm, tên, công thức, căn cứ, đơn vị chủ trì, ghi chú
 └─ Thành phần (key)       chiều, đơn vị tính, phân tổ, loại so sánh, bổ sung, monitor_only
     └─ Phân tổ (mã chuẩn) TOTAL, TH, THCS, THPT, L1, L6, TOAN, VAN, ANH, M1..M3, ...
Giá trị                     baseline và targets[năm], đánh địa chỉ values[thành_phần][phân_tổ]
```

1. **Thành phần.** Chỉ số không khai báo `components` có đúng một thành phần `main`. Trường để trống ở
   thành phần kế thừa từ chỉ số khi nạp, nên mã và API luôn thấy giá trị đầy đủ. `monitor_only: true`
   đánh dấu thành phần chỉ theo dõi (không được đặt chỉ tiêu).
2. **Đơn vị tính** là bảng `units` (tên, ký hiệu, `equivalence_threshold`, miền `min`/`max`).
   Ngưỡng tương đương của khoảng cách G thuộc về đơn vị, không còn là hằng số Go.
3. **Phân tổ** là bảng `breakdowns` mã ASCII in hoa, ổn định, kèm nhãn tiếng Việt. `TOTAL` luôn hợp lệ.
   Mã là khóa lưu trữ, không đổi khi đổi nhãn.
4. **Chỉ tiêu theo năm:** `targets: { 2027: {...}, 2028: {...} }`, năm phải thuộc `meta.period`.
   Thêm năm mới chỉ là thêm dòng YAML (sau này là dòng trong bảng `target`).
5. **Kiểm tra khi nạp:** tên trường sai là lỗi (`KnownFields`), mọi khóa giá trị phải là thành phần và
   phân tổ đã khai báo, giá trị trong miền của đơn vị, đơn vị chủ trì luôn được đối chiếu; gom hết lỗi
   báo một lần. Điểm đáng ngờ nhưng không sai (năm gốc và chỉ tiêu không có phân tổ chung, như E2) là
   cảnh báo, ghi log khi khởi động.
6. **Đánh giá** (`analytics`) theo từng (chỉ số, thành phần, phân tổ) với `Rule{chiều, ngưỡng}` lập từ
   thành phần và đơn vị. Không bao giờ trả Inf/NaN: tỷ số hoàn thành không xác định (vd tỷ lệ bỏ học 0%)
   thì để trống và kết luận đạt/chưa đạt bằng so sánh trực tiếp.

Lược đồ CSDL tương ứng (v0.5.0 trở đi):

| Bảng | Khóa |
|------|------|
| `indicator_component` | (indicator, component) |
| `breakdown` | code |
| `observation` | (indicator, component, school_year, unit, breakdown) + tử số, mẫu số, giá trị, nguồn |
| `target` | (indicator, component, year, breakdown) + giá trị, văn bản gốc |
| `benchmark` | (indicator, component, school_year, scope, breakdown) |

## Hệ quả

- API đổi (BREAKING): `target_2027` thành `targets`; `values` lồng hai cấp; thêm `components`;
  `total` thành `TOTAL`. Thêm `GET /api/v1/catalog/meta` trả nhãn phân tổ, đơn vị, loại so sánh.
- Danh mục dài hơn ở các chỉ số nhiều thành phần, nhưng chỉ số đơn giản vẫn ngắn nhờ kế thừa.
- Một số lựa chọn số hóa cần Sở xác nhận, đã ghi trong `notes`: D4 áp chỉ tiêu chung "trên 70%" cho từng
  nội dung bồi dưỡng; B8 chưa có ngưỡng tương đương cho chỉ số điểm so với cả nước.
- Sửa danh mục: chạy `cd backend && go test ./internal/catalog/`; nếu thay đổi có chủ đích làm đổi bản
  tóm tắt (số chỉ số, phân bố nhóm, thành phần nghịch, cảnh báo) thì chạy thêm `-update` và xem diff
  của `testdata/summary.golden.json` khi review.

## Phương án đã cân nhắc

- **Giữ một chiều cho chỉ số, tách B2-B4 thành chỉ số riêng:** đổi số lượng 41 chỉ số của văn bản gốc,
  không chấp nhận được.
- **Khóa phẳng `thành_phần.phân_tổ`:** ngắn hơn nhưng phải tách chuỗi, dễ gõ sai; khóa lồng hai cấp kiểm
  tra được bằng cấu trúc.
- **JSON Schema cho `catalog.yaml`:** tiện gợi ý trong editor nhưng phải giữ đồng bộ với kiểm tra trong Go;
  để sau, khi danh mục do người không lập trình sửa thường xuyên.
