import { createFileRoute } from '@tanstack/react-router'
import { requirePermission } from '@/app/context'
import { ReportsPage } from '@/features/reports'

export const Route = createFileRoute('/bao-cao')({
  beforeLoad: requirePermission('report:view'),
  component: ReportsPage,
})
