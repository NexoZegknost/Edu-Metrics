import { useSuspenseQuery } from '@tanstack/react-query'
import { useMemo } from 'react'
import { COMPARABILITY_LABEL, DIRECTION_LABEL, indicatorQueries, type Indicator } from '@/entities/indicator'
import { formatPercent } from '@/shared/lib/format'
import { Badge } from '@/shared/ui/badge'
import { Card, CardContent, CardHeader, CardTitle } from '@/shared/ui/card'
import { EChart } from '@/shared/ui/echart'
import { CHART_COLORS, type EChartOption } from '@/shared/ui/echart-core'
import { PageHeader } from '@/shared/ui/page-header'
import { Planned } from '@/shared/ui/state'

export function IndicatorDetailPage({ code }: { code: string }) {
  const { data: ind } = useSuspenseQuery(indicatorQueries.detail(code))
  const chart = useBaselineTargetChart(ind)

  return (
    <>
      <PageHeader
        title={`${ind.code}. ${ind.name}`}
        description={
          <span className="flex flex-wrap gap-2">
            <Badge variant="outline">Nhóm {ind.group}</Badge>
            <Badge variant="outline">{DIRECTION_LABEL[ind.direction]}</Badge>
            <Badge variant="outline">{COMPARABILITY_LABEL[ind.comparability]}</Badge>
            {ind.supplementary ? <Badge variant="outline">Chỉ số bổ sung</Badge> : null}
          </span>
        }
      />
      <div className="grid gap-4 lg:grid-cols-3">
        <Card className="lg:col-span-2">
          <CardHeader>
            <CardTitle>Năm gốc 2025 - 2026 và chỉ tiêu 2027</CardTitle>
          </CardHeader>
          <CardContent>
            {chart ? <EChart option={chart} /> : <p className="text-muted-foreground">Chưa có giá trị số để vẽ biểu đồ.</p>}
            <dl className="mt-6 grid gap-4 text-sm sm:grid-cols-2">
              <Field label="Năm gốc" value={ind.baseline.text} />
              <Field label="Chỉ tiêu 2027" value={ind.target_2027.text} />
            </dl>
          </CardContent>
        </Card>
        <Card>
          <CardHeader>
            <CardTitle>Cách tính và căn cứ</CardTitle>
          </CardHeader>
          <CardContent>
            <dl className="grid gap-3 text-sm">
              <Field label="Công thức" value={ind.formula} />
              <Field label="Nguồn so sánh" value={ind.comparison_source} />
              <Field label="Căn cứ trong Đề án" value={ind.basis} />
              <Field label="Đơn vị chủ trì" value={ind.lead_units.join(', ')} />
              {ind.breakdown?.length ? <Field label="Phân tổ" value={ind.breakdown.join(', ')} /> : null}
            </dl>
          </CardContent>
        </Card>
      </div>
      {ind.notes?.length ? (
        <Card className="mt-4">
          <CardHeader>
            <CardTitle>Điểm cần làm rõ</CardTitle>
          </CardHeader>
          <CardContent>
            <ul className="list-disc pl-5 text-sm">
              {ind.notes.map((n) => (
                <li key={n}>{n}</li>
              ))}
            </ul>
          </CardContent>
        </Card>
      ) : null}
      <div className="mt-4">
        <Planned version="v0.6.0">Xu hướng qua các năm học, so sánh giữa các xã và trường, khoảng cách G với ĐBSCL và cả nước.</Planned>
      </div>
    </>
  )
}

function Field({ label, value }: { label: string; value?: string }) {
  return (
    <div>
      <dt className="text-muted-foreground">{label}</dt>
      <dd>{value || '—'}</dd>
    </div>
  )
}

/** Biểu đồ cột năm gốc so với chỉ tiêu theo từng phân tổ (TH, THCS, THPT, total...). */
function useBaselineTargetChart(ind: Indicator): EChartOption | null {
  return useMemo(() => {
    const base = ind.baseline.values ?? {}
    const target = ind.target_2027.values ?? {}
    const keys = [...new Set([...Object.keys(base), ...Object.keys(target)])]
    if (keys.length === 0) return null
    const label = (k: string) => (k === 'total' ? 'Chung' : k)
    return {
      tooltip: { trigger: 'axis', valueFormatter: (v: unknown) => formatPercent(Number(v)) },
      legend: { bottom: 0 },
      grid: { left: 8, right: 16, top: 16, bottom: 36, containLabel: true },
      xAxis: { type: 'category', data: keys.map(label) },
      yAxis: { type: 'value', axisLabel: { formatter: (v: number) => formatPercent(v, 1) } },
      series: [
        { name: 'Năm gốc', type: 'bar', data: keys.map((k) => base[k] ?? null), itemStyle: { color: CHART_COLORS[3], borderRadius: [4, 4, 0, 0] } },
        { name: 'Chỉ tiêu 2027', type: 'bar', data: keys.map((k) => target[k] ?? null), itemStyle: { color: CHART_COLORS[1], borderRadius: [4, 4, 0, 0] } },
      ],
    }
  }, [ind])
}
