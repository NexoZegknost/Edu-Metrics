// Package stats cung cấp các phép thống kê mô tả và thống kê suy diễn dùng để
// phân tích bộ chỉ số chất lượng giáo dục. Package chỉ dùng thư viện chuẩn của Go,
// không phụ thuộc mô hình miền, để có thể kiểm thử độc lập.
//
// Thống kê mô tả (descriptive.go):
//   - trung bình, trung bình có trọng số (theo sĩ số), trung vị, phân vị (kiểu 7 như R/Excel),
//     phương sai, độ lệch chuẩn, hệ số biến thiên, độ lệch, độ nhọn;
//   - biểu đồ tần suất (quy tắc Freedman–Diaconis), xếp hạng có xử lý hạng bằng nhau;
//   - phát hiện ngoại lai theo hàng rào Tukey và điểm z vững (MAD).
//
// Thống kê suy diễn (inference.go, regression.go):
//   - khoảng tin cậy Wilson cho tỷ lệ, khoảng t cho trung bình;
//   - kiểm định z hai tỷ lệ (khoảng Newcombe cho hiệu số), kiểm định khi bình phương
//     đồng nhất nhiều đơn vị, kiểm định t Welch, tương quan Pearson/Spearman;
//   - hiệu chỉnh so sánh bội Benjamini–Hochberg; biểu đồ phễu (funnel plot) so sánh đơn vị
//     có quy mô khác nhau;
//   - hồi quy xu hướng tuyến tính, kiểm định Mann–Kendall và độ dốc Sen, dự báo kèm khoảng dự báo
//     và xác suất đạt chỉ tiêu.
//
// Quy ước: tỷ lệ phần trăm trong API nằm trong [0, 100]; hàm cấp thấp làm việc với tỷ lệ [0, 1]
// khi tên có chữ "Prop". Mức tin cậy truyền vào dạng 0,95.
package stats
