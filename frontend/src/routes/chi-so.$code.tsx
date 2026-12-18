import { createFileRoute } from '@tanstack/react-router'
import { requirePermission } from '@/app/context'
import { indicatorQueries } from '@/entities/indicator'
import { IndicatorDetailPage } from '@/features/indicators'

export const Route = createFileRoute('/chi-so/$code')({
  beforeLoad: requirePermission('dashboard:view'),
  loader: ({ context: { queryClient }, params }) =>
    Promise.all([
      queryClient.ensureQueryData(indicatorQueries.detail(params.code.toUpperCase())),
      queryClient.ensureQueryData(indicatorQueries.meta()),
    ]),
  component: function IndicatorDetailRoute() {
    const { code } = Route.useParams()
    return <IndicatorDetailPage code={code.toUpperCase()} />
  },
})
