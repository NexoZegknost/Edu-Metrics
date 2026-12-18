import { createFileRoute } from '@tanstack/react-router'
import { requirePermission } from '@/app/context'
import { indicatorQueries } from '@/entities/indicator'
import { IndicatorListPage } from '@/features/indicators'

export const Route = createFileRoute('/chi-so/')({
  beforeLoad: requirePermission('dashboard:view'),
  loader: ({ context: { queryClient } }) => queryClient.ensureQueryData(indicatorQueries.list()),
  component: IndicatorListPage,
})
