import type { Schemas } from '@/shared/api/client'

export type Indicator = Schemas['Indicator']
export type IndicatorGroup = Schemas['Group']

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

export function hasTarget(ind: Indicator): boolean {
  return Object.keys(ind.target_2027.values ?? {}).length > 0
}
