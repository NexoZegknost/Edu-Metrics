import { useSuspenseQuery } from '@tanstack/react-query'
import { Link } from '@tanstack/react-router'
import { useMemo } from 'react'
import { hasTarget, indicatorQueries, STATUS_LABEL, type IndicatorStatus } from '@/entities/indicator'
import { Badge } from '@/shared/ui/badge'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/shared/ui/card'
import { EChart } from '@/shared/ui/echart'
import { CHART_COLORS, type EChartOption } from '@/shared/ui/echart-core'
import { useGlobalFilters } from '@/shared/config/useGlobalFilters'
import { PageHeader } from '@/shared/ui/page-header'

const STATUSES: IndicatorStatus[] = ['met', 'equivalent', 'unmet', 'none']

export function OverviewPage() {
  const { year, group: groupFilter } = useGlobalFilters()
  const { data: groups } = useSuspenseQuery(indicatorQueries.groups())
  const { data: indicators } = useSuspenseQuery(indicatorQueries.list())
  const visibleGroups = groupFilter === 'all' ? groups : groups.filter((g) => g.code === groupFilter)

  const chart = useMemo<EChartOption>(
    () => ({
      tooltip: { trigger: 'axis' },
      grid: { left: 0, right: 8, top: 8, bottom: 0, containLabel: true },
      xAxis: { type: 'category', data: ['Loại 1', 'Loại 2', 'Loại 3', 'Loại 4'], axisTick: { show: false } },
      yAxis: { type: 'value', minInterval: 1, splitLine: { lineStyle: { type: 'dashed' } } },
      series: [{ type: 'bar', barMaxWidth: 40, itemStyle: { color: CHART_COLORS[1], borderRadius: [4, 4, 0, 0] }, data: [1, 2, 3, 4].map((k) => indicators.filter((i) => i.comparability === k).length) }],
    }),
    [indicators],
  )

  return (
    <>
      <PageHeader title="Tổng quan" description={`Năm học ${year} · Đánh giá bằng tỷ lệ %, không quy đổi điểm tổng hợp`} />

      <div className="mb-6 grid gap-4 sm:grid-cols-3">
        <Stat label="Chỉ số theo dõi" value={indicators.length} hint={`${groups.length} nhóm, A đến G`} />
        <Stat label="Có chỉ tiêu 2027" value={indicators.filter((i) => hasTarget(i)).length} hint="được tính đạt hoặc chưa đạt" />
        <Stat label="Chỉ số bổ sung" value={indicators.filter((i) => i.supplementary).length} hint="xác lập năm gốc 2026 - 2027" />
      </div>

      <div className="mb-4 flex flex-wrap items-center gap-2 text-sm text-muted-foreground">
        {STATUSES.map((s) => (
          <Badge key={s} variant={s}>{STATUS_LABEL[s]}</Badge>
        ))}
        <span>so với chỉ tiêu năm, ĐBSCL và cả nước (chênh ±0,5 điểm % là tương đương)</span>
      </div>

      <div className="mb-6 grid gap-4 md:grid-cols-2 lg:grid-cols-3">
        {visibleGroups.map((g) => {
          const items = indicators.filter((i) => i.group === g.code)
          return (
            <Card key={g.code} className="gap-4">
              <CardHeader>
                <CardDescription>Nhóm {g.code} · {items.length} chỉ số</CardDescription>
                <CardTitle>{g.name}</CardTitle>
              </CardHeader>
              <CardContent className="flex flex-wrap gap-1.5">
                {/* Chưa có số liệu năm báo cáo nên mọi chỉ số ở trạng thái "Chưa có số liệu". */}
                {items.map((i) => (
                  <Link key={i.code} to="/chi-so/$code" params={{ code: i.code }} search={(prev) => prev} title={i.name}>
                    <Badge variant="none" className="hover:bg-accent hover:text-accent-foreground">{i.code}</Badge>
                  </Link>
                ))}
              </CardContent>
            </Card>
          )
        })}
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Khả năng so sánh với ĐBSCL và cả nước</CardTitle>
          <CardDescription>Loại 1: Bộ đã công bố · Loại 2: thống kê ngành · Loại 3: cần thống nhất cách tính · Loại 4: tỉnh tự đo</CardDescription>
        </CardHeader>
        <CardContent>
          <EChart option={chart} className="h-56" />
        </CardContent>
      </Card>
    </>
  )
}

function Stat({ label, value, hint }: { label: string; value: number; hint: string }) {
  return (
    <Card className="gap-2">
      <CardHeader>
        <CardDescription>{label}</CardDescription>
        <CardTitle className="text-3xl tabular-nums">{value}</CardTitle>
      </CardHeader>
      <CardContent className="text-xs text-muted-foreground">{hint}</CardContent>
    </Card>
  )
}
