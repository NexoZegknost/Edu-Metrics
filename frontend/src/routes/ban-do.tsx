import { createFileRoute } from '@tanstack/react-router'
import { requirePermission } from '@/app/context'
import { MapPage } from '@/features/map'

export const Route = createFileRoute('/ban-do')({
  beforeLoad: requirePermission('map:view'),
  component: MapPage,
})
