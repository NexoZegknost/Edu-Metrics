/** Diễn giải kết quả thống kê bằng lời cho người dùng không chuyên. */

const LOCALE = 'vi-VN'

/** Định dạng giá trị p: "< 0,001" khi rất nhỏ. */
export function formatP(p: number): string {
  if (p < 0.001) return '< 0,001'
  return p.toLocaleString(LOCALE, { maximumFractionDigits: 3, minimumFractionDigits: 3 })
}

export function formatNum(v: number | null | undefined, digits = 2): string {
  if (v == null || Number.isNaN(v)) return '—'
  return v.toLocaleString(LOCALE, { maximumFractionDigits: digits })
}

/** Mức ý nghĩa thống kê theo giá trị p. */
export function significanceLabel(p: number, alpha: number): string {
  if (p >= alpha) return 'không có ý nghĩa thống kê'
  if (p < 0.001) return 'có ý nghĩa thống kê rất mạnh'
  if (p < 0.01) return 'có ý nghĩa thống kê mạnh'
  return 'có ý nghĩa thống kê'
}

/** Cỡ hiệu ứng Cohen's h hoặc d theo ngưỡng 0,2 / 0,5 / 0,8. */
export function effectSizeLabel(v: number): string {
  const a = Math.abs(v)
  if (a < 0.2) return 'rất nhỏ'
  if (a < 0.5) return 'nhỏ'
  if (a < 0.8) return 'vừa'
  return 'lớn'
}

/** Mức độ phân tán theo hệ số biến thiên (%). */
export function cvLabel(cv: number | undefined): string {
  if (cv == null) return 'chưa xác định'
  if (cv < 10) return 'đồng đều'
  if (cv < 20) return 'phân tán vừa'
  return 'phân tán mạnh'
}

/** Hình dạng phân bố theo độ lệch (skewness). */
export function skewLabel(s: number | undefined): string {
  if (s == null) return 'chưa đủ dữ liệu'
  if (Math.abs(s) < 0.5) return 'gần đối xứng'
  return s < 0 ? 'lệch trái (đuôi về phía giá trị thấp)' : 'lệch phải (đuôi về phía giá trị cao)'
}

/** Mức khả năng đạt chỉ tiêu theo xác suất (0..1). */
export function probabilityLabel(p: number): string {
  if (p >= 0.9) return 'gần như chắc chắn đạt'
  if (p >= 0.7) return 'nhiều khả năng đạt'
  if (p >= 0.3) return 'khó đoán'
  if (p >= 0.1) return 'ít khả năng đạt'
  return 'gần như không đạt'
}
