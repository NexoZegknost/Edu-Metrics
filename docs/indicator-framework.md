# Tóm tắt bộ chỉ số

Nguồn: *Bộ chỉ số theo dõi, đánh giá chất lượng giáo dục phổ thông tỉnh An Giang giai đoạn 2026 - 2030*,
xây dựng từ Đề án số 1393/ĐA-UBND ngày 16/4/2026 của UBND tỉnh. Dữ liệu chi tiết từng chỉ số:
[`data/indicators/catalog.yaml`](../data/indicators/catalog.yaml).

## 1. Cấu trúc

- **41 chỉ số, 7 nhóm**, mã A1 đến G5; năm gốc là năm học 2025 - 2026, chỉ tiêu theo mốc 2027 - 2030.
- **3 cấp độ theo dõi:** toàn tỉnh; xã, phường, đặc khu (102 đơn vị); cơ sở giáo dục.
- Đánh giá bằng **tỷ lệ %**, không chấm điểm, không quy đổi điểm tổng hợp.
- Mỗi chỉ số gồm: tên, cách tính, năm gốc, chỉ tiêu theo năm (hiện có mốc 2027), cách so sánh ĐBSCL/cả nước, căn cứ trong Đề án, đơn vị chủ trì.
- Chỉ số có nhiều phần được tách thành **thành phần**, mỗi thành phần có chiều và đơn vị riêng (ADR 0004):
  B2, B3, B4, D3 có thành phần nghịch "tỷ lệ chưa đạt" chỉ để theo dõi; D1 tách đạt chuẩn / trên chuẩn;
  D2 tách mức đáp ứng / trường đủ giáo viên môn; B8 tách điểm so với cả nước (đơn vị `index`) / tỷ lệ bài từ 5,0;
  D6, G3 tách (a), (b) với loại so sánh và tính chất bổ sung riêng.

| Nhóm | Nội dung                                                  | Số chỉ số |
|------|-----------------------------------------------------------|-----------|
| A    | Tiếp cận, duy trì và công bằng giáo dục                   | 8         |
| B    | Kết quả học tập, rèn luyện và kỳ thi                      | 8         |
| C    | Giáo dục mũi nhọn, ngoại ngữ, năng lực số và phân luồng   | 4         |
| D    | Đội ngũ cán bộ quản lý, giáo viên                         | 6         |
| E    | Cơ sở vật chất, thiết bị dạy học                          | 5         |
| F    | Quản trị, chuyển đổi số và phối hợp                       | 5         |
| G    | Phẩm chất, kỹ năng, sức khỏe và hỗ trợ học sinh           | 5         |

## 2. Phân loại theo khả năng so sánh

| Loại | Số chỉ số | Ý nghĩa |
|------|-----------|---------|
| 1 | 4  (A4, B7, B8, C1) | Bộ GDĐT đã công bố theo tỉnh |
| 2 | 20 | Có trong thống kê ngành, đề nghị Bộ và Sở các tỉnh vùng cung cấp |
| 3 | 11 | Phải thống nhất cách tính với các tỉnh vùng trước khi so sánh |
| 4 | 6  (A5, A8, F3, F5, G2, G5) | Tỉnh tự đo, trước mắt theo dõi nội tỉnh |

- **Chỉ số nghịch:** A2 (bỏ học), G1 (kỷ luật).
- **Chỉ số bổ sung** (Đề án chưa có chỉ tiêu riêng): A1, A5, A6, A7, A8, C2, D5, D6(b), E5, F3, F4, F5, G1, G3, G5.
- Chỉ số có chỉ tiêu 2027 đã lượng hóa: A2, B1, B2, B3, B4, B5, B6, B7, D1, D3, D4, E2, F2.

## 3. Phương pháp đánh giá hằng năm

1. Giá trị năm báo cáo.
2. Mức hoàn thành chỉ tiêu = thực hiện / chỉ tiêu × 100 (chỉ số nghịch tính ngược). Khi tỷ số không xác
   định (vd tỷ lệ bỏ học thực hiện 0%), để trống mức hoàn thành và kết luận đạt/chưa đạt bằng so sánh trực tiếp.
3. Mức tiến bộ so với năm trước, tính bằng điểm %.
4. Khoảng cách **G = X_AnGiang − X_thamchiếu** (điểm %, đổi dấu với chỉ số nghịch);
   |G| ≤ 0,5 là tương đương, > 0,5 cao hơn, < −0,5 thấp hơn (ngưỡng của đơn vị tỷ lệ %; khai báo trong `units`).

Kết quả chung của tỉnh = tỷ lệ chỉ số đạt chỉ tiêu năm. Chỉ số mới chỉ xác lập năm gốc 2026 - 2027,
bắt đầu so sánh từ báo cáo 2027. Bình quân ĐBSCL tính gia quyền trên 05 tỉnh, thành phố: Cần Thơ,
An Giang, Đồng Tháp, Vĩnh Long, Cà Mau. So sánh theo 3 tầng: toàn tỉnh → cấp học và địa bàn → cơ sở giáo dục.

Phụ lục dự kiến: I. Biểu theo dõi chi tiết nhóm A-G; II. Chỉ tiêu 2027-2030; III. Biểu đánh giá hằng năm
và bảng điều hành; IV. Nguồn dữ liệu.

## 4. Điểm cần làm rõ khi số hóa văn bản

| Chỉ số | Vấn đề |
|--------|--------|
| A2 | Chỉ tiêu TH 0,04% so với năm gốc 0,50%, nghi gõ nhầm (0,4%?) |
| B2, B3, F2, D4 | Chỉ tiêu 2027 thấp hơn năm gốc |
| B2 | Hai nguồn năm gốc lệch nhau (48,24% và 45,96%) |
| B1 | Biểu 2.5a 99,00% và báo cáo 2026 98,80%, khác cách tính |
| B6 | Bảng so sánh mục V.1 ghi nhầm mã "Tốt nghiệp THCS (B8)", đúng là B6 |
| C3 | "Chủ trì: GDPT11", nghi lỗi gõ; mẫu số cần xác định lại |
| D2 | Năm gốc và chỉ tiêu tính bằng số người thiếu, chưa quy về %; "thiếu còn" lớn hơn số thiếu năm gốc |
| E2 | Ba nguồn lệch nhau: 58,72%, 61,79%, 63,48%; cần thống nhất mẫu số sau sắp xếp |
| E3, E4 | Còn ghi chú biên tập ("Bổ sung phòng học...", "Bổ sung nội hàm"); E4 năm gốc tính theo thiết bị, công thức theo cơ sở |
| G3 | Còn ô trống "Số cả nước năm 2027: ……"; phần (a) loại 2, phần (b) loại 4 |
| A3 | Tài liệu Giám đốc nêu 85,37% tính theo trường, khác đơn vị tính |
