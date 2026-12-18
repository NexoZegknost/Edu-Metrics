import { createFileRoute } from '@tanstack/react-router'
import { requirePermission } from '@/app/context'
import { AdminPage } from '@/features/admin'

export const Route = createFileRoute('/quan-tri')({
  beforeLoad: requirePermission('admin:manage'),
  component: AdminPage,
})
