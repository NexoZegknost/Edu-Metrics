import { useNavigate } from '@tanstack/react-router'
import { EDUCATION_LEVELS, SCHOOL_YEARS, type GlobalFilters as Filters } from '@/shared/config/filters'
import { useGlobalFilters } from '@/shared/config/useGlobalFilters'
import { NativeSelect } from '@/shared/ui/form'

const GROUPS = ['all', 'A', 'B', 'C', 'D', 'E', 'F', 'G'] as const

/** Thanh lọc cố định đầu trang; giá trị nằm trên URL nên giữ được khi chuyển trang hoặc gửi link. */
export function GlobalFilters() {
  const search = useGlobalFilters()
  const navigate = useNavigate()
  const set = (patch: Partial<Filters>) => navigate({ to: '.', search: (prev) => ({ ...prev, ...patch }), replace: true })

  return (
    <div className="flex flex-wrap items-center gap-2">
      <NativeSelect aria-label="Năm học" className="w-40" value={search.year} onChange={(e) => set({ year: e.target.value as Filters['year'] })}>
        {SCHOOL_YEARS.map((y) => (
          <option key={y} value={y}>{y}</option>
        ))}
      </NativeSelect>
      <NativeSelect aria-label="Cấp học" className="w-40" value={search.level} onChange={(e) => set({ level: e.target.value as Filters['level'] })}>
        {EDUCATION_LEVELS.map((l) => (
          <option key={l.code} value={l.code}>{l.label}</option>
        ))}
      </NativeSelect>
      <NativeSelect aria-label="Nhóm chỉ số" className="w-40" value={search.group} onChange={(e) => set({ group: e.target.value as Filters['group'] })}>
        {GROUPS.map((g) => (
          <option key={g} value={g}>{g === 'all' ? 'Tất cả nhóm' : `Nhóm ${g}`}</option>
        ))}
      </NativeSelect>
    </div>
  )
}
