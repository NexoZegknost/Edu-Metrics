import { createRootRouteWithContext, Link, retainSearchParams } from '@tanstack/react-router'
import { AppShell } from '@/app/layout/AppShell'
import type { RouterContext } from '@/app/context'
import { GLOBAL_FILTER_KEYS, globalFilterSchema } from '@/shared/config/filters'

export const Route = createRootRouteWithContext<RouterContext>()({
  validateSearch: globalFilterSchema,
  // Giữ bộ lọc năm học / cấp học / nhóm khi chuyển trang.
  search: { middlewares: [retainSearchParams([...GLOBAL_FILTER_KEYS])] },
  component: AppShell,
  notFoundComponent: () => (
    <div className="py-16 text-center">
      <p className="text-lg font-medium">Không tìm thấy trang</p>
      <Link to="/" className="text-primary hover:underline">Về Tổng quan</Link>
    </div>
  ),
})
