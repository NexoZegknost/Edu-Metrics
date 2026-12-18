import { useSuspenseQuery } from '@tanstack/react-query'
import { IndicatorTable, indicatorQueries } from '@/entities/indicator'
import { useGlobalFilters } from '@/shared/config/useGlobalFilters'
import { PageHeader } from '@/shared/ui/page-header'

export function IndicatorListPage() {
  const { group } = useGlobalFilters()
  const { data } = useSuspenseQuery(indicatorQueries.list())
  const rows = group === 'all' ? data : data.filter((i) => i.group === group)
  return (
    <>
      <PageHeader title="Danh mục chỉ số" description={`${rows.length} chỉ số${group === 'all' ? '' : ` thuộc nhóm ${group}`}`} />
      <IndicatorTable data={rows} />
    </>
  )
}
