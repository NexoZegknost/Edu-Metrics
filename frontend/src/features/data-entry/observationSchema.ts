import { z } from 'zod'

/**
 * Lược đồ một dòng số liệu nhập theo đơn vị. Dùng chung cho biểu mẫu và (sau này) kiểm tra tệp Excel,
 * để quy tắc hợp lệ chỉ nằm ở một chỗ.
 */
export const observationSchema = z
  .object({
    indicatorCode: z.string().regex(/^[A-G][1-8]$/, 'Mã chỉ số không hợp lệ'),
    educationLevel: z.enum(['TH', 'THCS', 'THPT', 'GDTX', 'all']),
    numerator: z.coerce.number<string>().min(0, 'Tử số không âm'),
    denominator: z.coerce.number<string>().positive('Mẫu số phải lớn hơn 0'),
    source: z.string().trim().min(3, 'Ghi rõ nguồn số liệu'),
  })
  .refine((v) => v.denominator <= 0 || v.numerator <= v.denominator, { path: ['numerator'], message: 'Tử số không được lớn hơn mẫu số' })

export type ObservationInput = z.input<typeof observationSchema>
export type Observation = z.output<typeof observationSchema>

export function rateOf(o: Pick<Observation, 'numerator' | 'denominator'>): number {
  return (o.numerator / o.denominator) * 100
}
