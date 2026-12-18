import { QueryClient } from '@tanstack/react-query'
import { createRouter } from '@tanstack/react-router'
import { DEV_SESSION } from '@/shared/auth/session'
import { routeTree } from '@/routeTree.gen'

export const queryClient = new QueryClient({
  defaultOptions: { queries: { retry: 1, refetchOnWindowFocus: false } },
})

export const router = createRouter({
  routeTree,
  // TODO(v0.4.0): thay DEV_SESSION bằng phiên lấy từ API đăng nhập.
  context: { queryClient, session: DEV_SESSION },
  defaultPreload: 'intent', // tải trước dữ liệu khi rê chuột vào liên kết
  defaultPreloadStaleTime: 0, // để TanStack Query quản lý cache
  scrollRestoration: true,
})

declare module '@tanstack/react-router' {
  interface Register {
    router: typeof router
  }
}
