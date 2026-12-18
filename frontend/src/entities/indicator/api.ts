import { queryOptions } from '@tanstack/react-query'
import { api, unwrap } from '@/shared/api/client'

/**
 * Khai báo truy vấn tập trung theo thực thể: khóa cache + hàm tải.
 * Dùng chung cho component (useQuery) và loader của route (ensureQueryData / prefetch).
 */
export const indicatorQueries = {
  /** Bảng tra cứu của danh mục: nhãn phân tổ, đơn vị tính, loại so sánh, đơn vị chủ trì. */
  meta: () =>
    queryOptions({
      queryKey: ['catalog-meta'],
      queryFn: async () => unwrap(await api.GET('/api/v1/catalog/meta')),
      staleTime: 60 * 60 * 1000,
    }),
  groups: () =>
    queryOptions({
      queryKey: ['groups'],
      queryFn: async () => unwrap(await api.GET('/api/v1/groups')),
      staleTime: 60 * 60 * 1000, // danh mục ít thay đổi
    }),
  list: () =>
    queryOptions({
      queryKey: ['indicators'],
      queryFn: async () => unwrap(await api.GET('/api/v1/indicators')),
      staleTime: 60 * 60 * 1000,
    }),
  detail: (code: string) =>
    queryOptions({
      queryKey: ['indicators', code],
      queryFn: async () => unwrap(await api.GET('/api/v1/indicators/{code}', { params: { path: { code } } })),
      staleTime: 60 * 60 * 1000,
    }),
}
