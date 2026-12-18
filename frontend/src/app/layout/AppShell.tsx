import { Link, Outlet, useRouteContext } from '@tanstack/react-router'
import { GraduationCap } from 'lucide-react'
import { AppModules } from '@/app/modules'
import { can } from '@/shared/auth/session'
import { GlobalFilters } from './GlobalFilters'

/** Khung giao diện kiểu sidebar của shadcn/ui: menu sinh từ sổ đăng ký phân hệ, lọc theo quyền. */
export function AppShell() {
  const { session } = useRouteContext({ from: '__root__' })
  const modules = AppModules.filter((m) => can(session, m.permission))

  return (
    <div className="flex min-h-svh">
      <aside className="hidden w-60 shrink-0 flex-col border-r bg-muted/40 md:flex">
        <div className="flex h-14 items-center gap-2 border-b px-4">
          <span className="flex size-8 items-center justify-center rounded-lg bg-primary text-primary-foreground">
            <GraduationCap className="size-4" aria-hidden />
          </span>
          <span className="font-semibold">EduMetrics</span>
        </div>
        <nav className="flex flex-col gap-1 p-2">
          {modules.map((m) => (
            <Link
              key={m.id}
              to={m.to}
              search={(prev) => prev}
              activeOptions={{ exact: m.to === '/', includeSearch: false }}
              className="flex h-8 items-center gap-2 rounded-md px-2 text-sm text-muted-foreground hover:bg-accent hover:text-accent-foreground"
              activeProps={{ className: 'bg-accent font-medium text-accent-foreground' }}
            >
              <m.icon className="size-4" aria-hidden />
              {m.label}
            </Link>
          ))}
        </nav>
        <div className="mt-auto border-t p-4 text-sm">
          <p className="font-medium">{session?.userName ?? 'Chưa đăng nhập'}</p>
          <p className="text-muted-foreground">{session?.unit.name}</p>
        </div>
      </aside>
      <div className="flex min-w-0 flex-1 flex-col">
        <header className="sticky top-0 z-10 flex h-14 items-center border-b bg-background/95 px-6 backdrop-blur">
          <GlobalFilters />
        </header>
        <main className="mx-auto w-full max-w-6xl flex-1 p-6">
          <Outlet />
        </main>
      </div>
    </div>
  )
}
