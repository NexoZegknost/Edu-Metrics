# Phân tích thống kê

Tài liệu này mô tả phân hệ thống kê của EduMetrics: các phương pháp, API, bộ biểu đồ và quy ước trình bày.
Mã nguồn: `backend/internal/stats` (tính toán), `backend/internal/httpapi/stats.go` (API),
`frontend/src/entities/stats` (truy vấn, biểu đồ, diễn giải), `frontend/src/features/statistics` (trang **Phân tích thống kê**, đường dẫn `/thong-ke`).

## 1. Nguyên tắc

- Mọi phép tính nằm ở backend Go, chỉ dùng thư viện chuẩn; giá trị tham chiếu trong test được đối chiếu với SciPy.
- Chỉ số của bộ chỉ số chủ yếu là **tỷ lệ** (tử số / mẫu số). Vì vậy ưu tiên phương pháp cho tỷ lệ
  (khoảng Wilson, kiểm định hai tỷ lệ, biểu đồ phễu) thay cho phương pháp cho biến liên tục.
- Đơn vị có quy mô rất khác nhau (trường 150 học sinh và xã 3.000 học sinh), nên **không xếp hạng thô**
  mà xét khoảng tin cậy và giới hạn phễu theo quy mô.
- Chỉ số nghịch (bỏ học, vi phạm...) được đổi dấu ở bước so sánh để "dương luôn là tốt hơn".
- Kết quả luôn kèm **nhận xét bằng lời** cho người không chuyên; chuỗi năm ngắn thì nói rõ độ bất định.

## 2. Thống kê mô tả

| Đại lượng | Cách tính | Ghi chú |
| --- | --- | --- |
| Trung bình cộng, trung bình theo quy mô | Σx/n; Σw·x/Σw (w = mẫu số) | Trung bình theo quy mô của tỷ lệ bằng tỷ lệ chung |
| Trung vị, tứ phân vị | Phân vị kiểu 7 (Hyndman–Fan), như R và `PERCENTILE.INC` của Excel | Có bản theo trọng số |
| Độ lệch chuẩn, sai số chuẩn | Phương sai mẫu chia n − 1 | |
| Hệ số biến thiên CV | SD / \|trung bình\| × 100 | < 10% đồng đều; 10–20% phân tán vừa; > 20% phân tán mạnh |
| Độ lệch, độ nhọn | G1, G2 hiệu chỉnh mẫu (như `scipy.stats.skew(bias=False)`) | |
| Biểu đồ tần suất | Quy tắc Freedman–Diaconis, dự phòng Sturges | |
| Ngoại lai | Hàng rào Tukey Q1 − 1,5·IQR, Q3 + 1,5·IQR; cực trị ngoài 3·IQR; điểm z vững 0,6745·(x − trung vị)/MAD | |
| Xếp hạng | Hạng trung bình khi bằng nhau (`RANK.AVG`), thứ hạng phần trăm | |

## 3. Thống kê suy diễn

| Bài toán | Phương pháp | Endpoint |
| --- | --- | --- |
| Khoảng tin cậy của một tỷ lệ | Wilson (đúng cả khi tỷ lệ gần 0% hay 100%, mẫu nhỏ) | trong `proportions`, `compare-proportions` |
| Khoảng tin cậy của trung bình | Student t | `describe` |
| Hai đơn vị hoặc hai năm khác nhau không? | Kiểm định z hai tỷ lệ; khoảng Newcombe cho hiệu số; cỡ hiệu ứng Cohen h | `compare-proportions` |
| Hai nhóm có trung bình khác nhau không? | Kiểm định t Welch; Cohen d | `compare-means` |
| Các đơn vị có cùng tỷ lệ không? | Khi bình phương đồng nhất k×2; Cramér V; cảnh báo ô kỳ vọng < 5 | `proportions` |
| Đơn vị nào bất thường so với tham chiếu? | Biểu đồ phễu Spiegelhalter, giới hạn 95% và 99,8%; hệ số phân tán φ, tùy chọn nới giới hạn √φ; giá trị q Benjamini–Hochberg | `proportions` |
| Hai chỉ số có liên quan? | Pearson (khoảng Fisher z), Spearman; hồi quy tuyến tính | `correlation` |
| Nhiều chỉ số cùng lúc | Ma trận Pearson/Spearman kèm p và q (Benjamini–Hochberg) | `correlation-matrix` |
| Xã nào kéo tỷ lệ chung lên/xuống? | Phân rã chính xác c_i = x_i(sau)/N(sau) − x_i(trước)/N(trước), Σc_i = thay đổi tỷ lệ chung | `contributions` |

## 4. Xu hướng và dự báo

`POST /api/v1/stats/forecast` nhận chuỗi năm `(x, y)`, các năm cần dự báo, chỉ tiêu và chiều chỉ số:

1. **Kiểm định xu hướng Mann–Kendall** (phi tham số, hợp với chuỗi 5–10 năm) và **độ dốc Sen** (mức thay đổi mỗi năm, vững với ngoại lai).
2. **Hồi quy xu hướng** bình phương nhỏ nhất. Với tỷ lệ %, dùng `scale: "logit"`: ước lượng trên logit(p) rồi đổi ngược,
   nên dự báo luôn nằm trong (0; 100) và tự chậm lại khi gần 100% (hiệu ứng trần).
3. Mỗi năm dự báo có **khoảng tin cậy của đường xu hướng** và **khoảng dự báo** (cho giá trị thực tế của một năm, rộng hơn).
4. **Xác suất đạt chỉ tiêu** = P(Y_mới ≥ chỉ tiêu) theo phân phối dự báo Student t với n − 2 bậc tự do
   (chỉ số nghịch: P(Y_mới ≤ chỉ tiêu)). Kèm năm dự kiến đường xu hướng chạm chỉ tiêu.

Giới hạn: giả định xu hướng giữ nguyên; chuỗi càng ngắn thì khoảng dự báo càng rộng, đây là thông tin thật chứ không phải lỗi.

## 5. API

Tất cả là `POST`, thân JSON, khai báo trong `backend/api/openapi.yaml` (thẻ `stats`). Lỗi trả về
`application/problem+json` theo RFC 9457: 400 khi JSON sai hoặc có trường lạ, 413 khi thân quá 1 MiB, 422 khi dữ liệu không phân tích được
(ví dụ tử số > mẫu số, dãy hằng, ít hơn 3 năm). Mỗi dãy tối đa 20.000 phần tử. `confidence` mặc định 0,95, trong [0,5; 1).

Các endpoint nhận dữ liệu trong thân request, không phụ thuộc kho dữ liệu: khi có kho số liệu, trang chi tiết chỉ số chỉ cần
lấy số liệu đã duyệt rồi gửi vào cùng các endpoint này.

## 6. Bộ biểu đồ và phong cách trình bày

Biểu đồ dựng bằng ECharts, khai báo trong `frontend/src/entities/stats/charts.ts`, mỗi hàm là hàm thuần nhận kết quả API.

| Mục đích | Biểu đồ |
| --- | --- |
| Toàn cảnh | Đồng hồ tiến độ đạt chỉ tiêu; radar 7 nhóm (tỉnh, ĐBSCL, cả nước); bảng nhiệt trạng thái 41 chỉ số |
| Mô tả | Biểu đồ tần suất kèm đường cong chuẩn; biểu đồ hộp ghi tên ngoại lai; Q-Q chuẩn; cột xếp hạng; cột chồng theo cấp học |
| So sánh | Dumbbell tỉnh – ĐBSCL – cả nước; khoảng cách G có vùng tương đương ±0,5 điểm %; thác nước đóng góp từng xã |
| Suy diễn | Biểu đồ phễu; forest plot khoảng tin cậy; ma trận tương quan; tán xạ kèm đường hồi quy và phương trình |
| Dự báo | Xu hướng đến 2030 kèm dải tin cậy, dải dự báo, đường chỉ tiêu; cột xác suất đạt chỉ tiêu |

**Phong cách văn bản hành chính** (theme `edumetrics-official` trong `frontend/src/shared/ui/echart-core.ts`):

- Chữ Times New Roman; tiêu đề in đậm căn giữa; dòng nguồn số liệu in nghiêng dưới tiêu đề.
- Bảng màu trầm, in đen trắng vẫn phân biệt được: xanh than, cam đất, xanh rêu, vàng đồng...; màu ngữ nghĩa thống nhất
  đạt (xanh rêu), tương đương (vàng đồng), chưa đạt (đỏ), chưa có số liệu (xám).
- Luôn có chú giải ở chân biểu đồ. **Đường tham chiếu** (trung bình, trung vị, chỉ tiêu, mốc xác suất) là các mục riêng trong chú giải
  kèm giá trị, nên không ghi chữ trên vùng vẽ và không đè lên dữ liệu.
- Chống đè chữ: nhãn tự ẩn khi chồng nhau, nhãn trục dài được cắt kèm dấu "...", lưới chừa chỗ cố định cho tiêu đề và chú giải,
  nhãn trên cột chỉ hiện khi phần đủ lớn.
- Số viết theo kiểu Việt Nam: dấu phẩy thập phân, dấu chấm phân cách hàng nghìn.

**Xuất ảnh**: mọi biểu đồ có tiêu đề đều có nút **PNG** (1600×900, độ phân giải gấp đôi) và **SVG** (vector).
Ảnh xuất được vẽ lại ở kích thước cố định, không phụ thuộc cửa sổ trình duyệt, tên tệp là tiêu đề không dấu.

## 7. Việc tiếp theo

- Nối trang với số liệu thật khi có kho dữ liệu (thay `sampleData.ts`); dùng các endpoint này trong trang chi tiết từng chỉ số.
- Gộp nhiều biểu đồ thành báo cáo PDF/Word theo mẫu của Sở, kèm bảng số liệu và nhận xét tự động; xuất bảng số liệu ra Excel.
- Biểu đồ theo nhóm còn thiếu dữ liệu đầu vào: boxplot điểm thi theo môn, tháp tuổi giáo viên, bảng nhiệt trường × tiêu chí chuyển đổi số.
