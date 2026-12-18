import type { Schemas } from '@/shared/api/client'

export type Indicator = Schemas['Indicator']
export type IndicatorComponent = Schemas['Component']
export type IndicatorGroup = Schemas['Group']
export type CatalogMeta = Schemas['CatalogMeta']

/** Năm chỉ tiêu đầu tiên của giai đoạn (Phụ lục II); các năm sau nằm trong `targets`. */
export const FIRST_TARGET_YEAR = 2027

/** Mã phân tổ "toàn bộ". */
export const TOTAL = 'TOTAL'

export const COMPARABILITY_LABEL: Record<number, string> = {
  1: 'Loại 1 · Bộ đã công bố theo tỉnh',
  2: 'Loại 2 · Có trong thống kê ngành',
  3: 'Loại 3 · Cần thống nhất cách tính',
  4: 'Loại 4 · Tỉnh tự đo',
}

export const DIRECTION_LABEL: Record<Indicator['direction'], string> = {
  positive: 'Thuận (càng cao càng tốt)',
  inverse: 'Nghịch (càng thấp càng tốt)',
}

/** Trạng thái hiển thị của một chỉ số trong năm báo cáo. */
export type IndicatorStatus = 'met' | 'equivalent' | 'unmet' | 'none'

export const STATUS_LABEL: Record<IndicatorStatus, string> = {
  met: 'Đạt',
  equivalent: 'Tương đương',
  unmet: 'Chưa đạt',
  none: 'Chưa có số liệu',
}

/** Các năm có chỉ tiêu (đã sắp xếp tăng dần). */
export function targetYears(ind: Indicator): number[] {
  return Object.keys(ind.targets)
    .map(Number)
    .sort((a, b) => a - b)
}

/** Chỉ số có chỉ tiêu lượng hóa trong năm hay không (chỉ những chỉ số này mới tính đạt / chưa đạt). */
export function hasTarget(ind: Indicator, year: number = FIRST_TARGET_YEAR): boolean {
  const values = ind.targets[String(year)]?.values ?? {}
  return Object.values(values).some((byBreakdown) => Object.keys(byBreakdown).length > 0)
}

/** Nhãn hiển thị của mã phân tổ, lấy từ danh mục; TOTAL hiển thị là "Chung". */
export function breakdownLabel(code: string, meta?: Pick<CatalogMeta, 'breakdowns'>): string {
  if (code === TOTAL) return 'Chung'
  return meta?.breakdowns[code] ?? code
}
