import { useQuery } from '@tanstack/react-query'
import { useMemo } from 'react'
import { EChart } from '@/shared/ui/echart'
import { echarts, type EChartOption } from '@/shared/ui/echart-core'
import { useGlobalFilters } from '@/shared/config/useGlobalFilters'
import { PageHeader } from '@/shared/ui/page-header'
import { Planned } from '@/shared/ui/state'

const GEO_URL = '/geo/an-giang-xa.json'
const MAP_NAME = 'an-giang-xa'

/** Bản đồ tô màu theo xã. Cần tệp ranh giới xã (GeoJSON) đặt tại public/geo/an-giang-xa.json. */
export function MapPage() {
  const { year } = useGlobalFilters()
  const geo = useQuery({
    queryKey: ['geo', MAP_NAME],
    queryFn: async () => {
      const res = await fetch(GEO_URL)
      if (!res.ok) return null
      const json = await res.json()
      echarts.registerMap(MAP_NAME, json)
      return json as object
    },
    staleTime: Infinity,
  })

  const option = useMemo<EChartOption>(
    () => ({
      tooltip: { trigger: 'item' },
      visualMap: { min: 0, max: 100, calculable: true, left: 8, bottom: 8, inRange: { color: ['#e76e50', '#e8c468', '#2a9d90'] } },
      series: [{ type: 'map', map: MAP_NAME, roam: true, data: [] }],
    }),
    [],
  )

  return (
    <>
      <PageHeader title="Bản đồ theo xã, phường, đặc khu" description={`Năm học ${year}`} />
      {geo.isLoading ? null : geo.data ? (
        <EChart option={option} className="h-[560px]" />
      ) : (
        <Planned version="v0.6.0">
          Chưa có tệp ranh giới hành chính. Đặt GeoJSON của 102 xã, phường, đặc khu vào <code>frontend/public/geo/an-giang-xa.json</code>
          (thuộc tính <code>name</code> trùng tên đơn vị) để hiển thị bản đồ; giá trị chỉ số theo xã có khi hoàn thành phân hệ lưu trữ.
        </Planned>
      )}
    </>
  )
}
