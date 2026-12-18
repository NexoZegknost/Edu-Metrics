import type { Count } from '@/entities/stats'

export interface ParsedCounts {
  units: Count[]
  errors: string[]
}

/**
 * Đọc dữ liệu dạng bảng "tên, tử số, mẫu số" (phân cách bằng dấu phẩy, chấm phẩy hoặc tab,
 * dán trực tiếp từ Excel được). Bỏ qua dòng tiêu đề và dòng trống; số dùng dấu chấm hoặc phẩy thập phân
 * khi phân cách cột không phải dấu phẩy.
 */
export function parseCounts(text: string): ParsedCounts {
  const units: Count[] = []
  const errors: string[] = []
  const seen = new Set<string>()
  text.split(/\r?\n/).forEach((raw, i) => {
    const line = raw.trim()
    if (!line) return
    const sep = line.includes('\t') ? '\t' : line.includes(';') ? ';' : ','
    const cells = line.split(sep).map((c) => c.trim())
    if (cells.length < 3) {
      errors.push(`Dòng ${i + 1}: cần 3 cột (tên, tử số, mẫu số)`)
      return
    }
    const num = (s: string) => Number(sep === ',' ? s : s.replace(/\./g, '').replace(',', '.'))
    const [label = '', a = '', b = ''] = cells
    const x = num(a)
    const n = num(b)
    if (Number.isNaN(x) || Number.isNaN(n)) {
      if (units.length === 0 && errors.length === 0) return // dòng tiêu đề
      errors.push(`Dòng ${i + 1}: tử số hoặc mẫu số không phải số`)
      return
    }
    if (n <= 0 || x < 0 || x > n) {
      errors.push(`Dòng ${i + 1}: cần 0 ≤ tử số ≤ mẫu số và mẫu số > 0`)
      return
    }
    if (seen.has(label)) {
      errors.push(`Dòng ${i + 1}: trùng tên "${label}"`)
      return
    }
    seen.add(label)
    units.push({ label, numerator: x, denominator: n })
  })
  return { units, errors }
}

export function formatCounts(units: Count[]): string {
  return ['Đơn vị,Tử số,Mẫu số', ...units.map((u) => `${u.label ?? ''},${u.numerator},${u.denominator}`)].join('\n')
}
