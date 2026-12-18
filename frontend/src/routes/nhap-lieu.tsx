import { createFileRoute } from '@tanstack/react-router'
import { requirePermission } from '@/app/context'
import { indicatorQueries } from '@/entities/indicator'
import { DataEntryPage } from '@/features/data-entry'

export const Route = createFileRoute('/nhap-lieu')({
  beforeLoad: requirePermission('data:enter'),
  loader: ({ context: { queryClient } }) => queryClient.ensureQueryData(indicatorQueries.list()),
  component: DataEntryPage,
})
