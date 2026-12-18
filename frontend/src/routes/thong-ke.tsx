import { createFileRoute } from '@tanstack/react-router'
import { requirePermission } from '@/app/context'
import { indicatorQueries } from '@/entities/indicator'
import { StatisticsPage } from '@/features/statistics'

export const Route = createFileRoute('/thong-ke')({
  beforeLoad: requirePermission('dashboard:view'),
  loader: ({ context }) =>
    Promise.all([context.queryClient.ensureQueryData(indicatorQueries.groups()), context.queryClient.ensureQueryData(indicatorQueries.list())]),
  component: StatisticsPage,
})
