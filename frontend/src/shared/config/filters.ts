import { z } from 'zod'

/** Năm học theo dõi: 2025-2026 là năm gốc, đến hết giai đoạn 2026-2030. */
export const SCHOOL_YEARS = ['2025-2026', '2026-2027', '2027-2028', '2028-2029', '2029-2030'] as const
export const EDUCATION_LEVELS = [
  { code: 'all', label: 'Tất cả cấp học' },
  { code: 'TH', label: 'Tiểu học' },
  { code: 'THCS', label: 'THCS' },
  { code: 'THPT', label: 'THPT' },
  { code: 'GDTX', label: 'GDTX' },
] as const

/**
 * Bộ lọc toàn cục, lưu trên URL (?year=...&level=...&group=...) để gửi đường link
 * cho đồng nghiệp là thấy đúng màn hình. Tham số không có hoặc sai thì bỏ qua và dùng mặc định
 * (đọc qua useGlobalFilters), nhờ vậy URL gọn và mọi liên kết không phải truyền đủ bộ lọc.
 */
export const globalFilterSchema = z.object({
  year: z.enum(SCHOOL_YEARS).optional().catch(undefined),
  level: z.enum(['all', 'TH', 'THCS', 'THPT', 'GDTX']).optional().catch(undefined),
  group: z.enum(['all', 'A', 'B', 'C', 'D', 'E', 'F', 'G']).optional().catch(undefined),
})

export const DEFAULT_FILTERS = { year: '2025-2026', level: 'all', group: 'all' } as const satisfies Required<
  z.infer<typeof globalFilterSchema>
>

export type GlobalFilters = Required<z.infer<typeof globalFilterSchema>>

/** Áp giá trị mặc định cho bộ lọc đọc từ URL. */
export function withDefaults(search: z.infer<typeof globalFilterSchema>): GlobalFilters {
  return {
    year: search.year ?? DEFAULT_FILTERS.year,
    level: search.level ?? DEFAULT_FILTERS.level,
    group: search.group ?? DEFAULT_FILTERS.group,
  }
}
export const GLOBAL_FILTER_KEYS = ['year', 'level', 'group'] as const
