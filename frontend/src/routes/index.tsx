import { createFileRoute } from '@tanstack/react-router'
import { requirePermission } from '@/app/context'
import { indicatorQueries } from '@/entities/indicator'
import { OverviewPage } from '@/features/overview'

export const Route = createFileRoute('/')({
  beforeLoad: requirePermission('dashboard:view'),
  loader: ({ context: { queryClient } }) =>
    Promise.all([queryClient.ensureQueryData(indicatorQueries.groups()), queryClient.ensureQueryData(indicatorQueries.list())]),
  component: OverviewPage,
})
