/** Định dạng số theo quy ước tiếng Việt: 12,5% ; 48.454 ; +0,07 điểm %. */
const LOCALE = 'vi-VN'

export function formatPercent(value: number | null | undefined, digits = 2): string {
  if (value == null || Number.isNaN(value)) return '—'
  return `${value.toLocaleString(LOCALE, { minimumFractionDigits: 0, maximumFractionDigits: digits })}%`
}

export function formatNumber(value: number | null | undefined): string {
  if (value == null || Number.isNaN(value)) return '—'
  return value.toLocaleString(LOCALE)
}

export function formatPP(value: number | null | undefined, digits = 2): string {
  if (value == null || Number.isNaN(value)) return '—'
  const sign = value > 0 ? '+' : value < 0 ? '−' : ''
  return `${sign}${Math.abs(value).toLocaleString(LOCALE, { maximumFractionDigits: digits })} điểm %`
}
