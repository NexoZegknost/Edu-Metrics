import type { ReactNode } from 'react'

/** Trạng thái lỗi / phần chưa làm dùng chung cho mọi trang. */
export function ErrorState({ error }: { error: unknown }) {
  return (
    <div role="alert" className="rounded-lg border border-destructive/40 px-4 py-3 text-sm text-destructive">
      Không tải được dữ liệu. {error instanceof Error ? error.message : ''}
    </div>
  )
}

export function Planned({ version, children }: { version: string; children: ReactNode }) {
  return (
    <div className="rounded-xl border border-dashed p-6 text-sm text-muted-foreground">
      <p className="mb-1 font-medium text-foreground">Dự kiến có ở {version}</p>
      {children}
    </div>
  )
}
