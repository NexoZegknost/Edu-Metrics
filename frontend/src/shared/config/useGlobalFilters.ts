import { useSearch } from '@tanstack/react-router'
import { withDefaults, type GlobalFilters } from './filters'

/** Đọc bộ lọc toàn cục (năm học, cấp học, nhóm) từ URL, đã áp mặc định. */
export function useGlobalFilters(): GlobalFilters {
  return withDefaults(useSearch({ from: '__root__' }))
}
