import type { QueryClient } from '@tanstack/react-query'
import { redirect } from '@tanstack/react-router'
import { can, type Permission, type Session } from '@/shared/auth/session'

/** Ngữ cảnh truyền cho mọi route (dependency injection của TanStack Router). */
export interface RouterContext {
  queryClient: QueryClient
  session: Session | null
}

/** Dùng trong beforeLoad của route: thiếu quyền thì về trang Tổng quan. */
export function requirePermission(permission: Permission) {
  return ({ context }: { context: RouterContext }) => {
    if (!can(context.session, permission)) {
      throw redirect({ to: '/' })
    }
  }
}
