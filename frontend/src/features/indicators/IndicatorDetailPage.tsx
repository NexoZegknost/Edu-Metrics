import { useSuspenseQuery } from '@tanstack/react-query'
import { useMemo } from 'react'
import {
  breakdownLabel,
  COMPARABILITY_LABEL,
  DIRECTION_LABEL,
  indicatorQueries,
  targetYears,
  type CatalogMeta,
  type Indicator,
} from '@/entities/indicator'
import { formatNumber, formatPercent } from '@/shared/lib/format'
import { Badge } from '@/shared/ui/badge'
import { Card, CardContent, CardHeader, CardTitle } from '@/shared/ui/card'
import { EChart } from '@/shared/ui/echart'
import { CHART_COLORS, type EChartOption } from '@/shared/ui/echart-core'
import { PageHeader } from '@/shared/ui/page-header'
import { Planned } from '@/shared/ui/state'

export function IndicatorDetailPage({ code }: { code: string }) {
  const { data: ind } = useSuspenseQuery(indicatorQueries.detail(code))
  const { data: meta } = useSuspenseQuery(indicatorQueries.meta())
  const chart = useBaselineTargetChart(ind, meta)
  const years = targetYears(ind)
  const multi = ind.components.length > 1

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
            <CardTitle>
              Năm gốc {meta.meta.baseline_year.replace('-', ' - ')} và chỉ tiêu {years.length ? years.join(', ') : ''}
            </CardTitle>
          </CardHeader>
          <CardContent>
            {chart ? <EChart option={chart} /> : <p className="text-muted-foreground">Chưa có giá trị số để vẽ biểu đồ.</p>}
            <dl className="mt-6 grid gap-4 text-sm sm:grid-cols-2">
              <Field label="Năm gốc" value={ind.baseline.text} />
              {years.map((y) => (
                <Field key={y} label={`Chỉ tiêu ${y}`} value={ind.targets[String(y)]?.text} />
              ))}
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
              {ind.breakdown?.length ? (
                <Field label="Phân tổ" value={ind.breakdown.map((b) => breakdownLabel(b, meta)).join(', ')} />
              ) : null}
              {multi ? (
                <div>
                  <dt className="text-muted-foreground">Thành phần</dt>
                  <dd>
                    <ul className="list-disc pl-5">
                      {ind.components.map((c) => (
                        <li key={c.key}>
                          {c.name}
                          {c.direction !== ind.direction ? (c.direction === 'inverse' ? ' (nghịch)' : ' (thuận)') : ''}
                          {c.monitor_only ? ', chỉ theo dõi' : ''}
                        </li>
                      ))}
                    </ul>
                  </dd>
                </div>
              ) : null}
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

/** Biểu đồ cột năm gốc so với chỉ tiêu theo từng (thành phần, phân tổ). */
function useBaselineTargetChart(ind: Indicator, meta: CatalogMeta): EChartOption | null {
  return useMemo(() => {
    const multi = ind.components.length > 1
    const allPercent = ind.components.every((c) => c.unit === 'percent')
    const fmt = (v: number, digits?: number) => (allPercent ? formatPercent(v, digits) : formatNumber(v))
    const measures = [
      { name: 'Năm gốc', values: ind.baseline.values ?? {} },
      ...targetYears(ind).map((y) => ({ name: `Chỉ tiêu ${y}`, values: ind.targets[String(y)]?.values ?? {} })),
    ].filter((m) => Object.keys(m.values).length > 0)
    // Mỗi cột là một cặp (thành phần, phân tổ), theo thứ tự khai báo thành phần.
    // Nhãn trục bị cắt cho gọn; tên đầy đủ hiện trong tooltip.
    const keys: { component: string; breakdown: string; label: string }[] = []
    for (const c of ind.components) {
      const seen = new Set<string>()
      for (const m of measures) for (const b of Object.keys(m.values[c.key] ?? {})) seen.add(b)
      for (const b of seen) {
        const bl = breakdownLabel(b, meta)
        keys.push({ component: c.key, breakdown: b, label: multi ? `${bl} · ${c.name}` : bl })
      }
    }
    if (keys.length === 0) return null
    return {
      tooltip: { trigger: 'axis', valueFormatter: (v: unknown) => fmt(Number(v)) },
      legend: { bottom: 0 },
      grid: { left: 8, right: 16, top: 16, bottom: 36, containLabel: true },
      xAxis: { type: 'category', data: keys.map((k) => k.label), axisLabel: { interval: 0, width: 110, overflow: 'truncate' } },
      yAxis: { type: 'value', axisLabel: { formatter: (v: number) => fmt(v, 1) } },
      series: measures.map((m, i) => ({
        name: m.name,
        type: 'bar',
        data: keys.map((k) => m.values[k.component]?.[k.breakdown] ?? null),
        itemStyle: { color: CHART_COLORS[i === 0 ? 3 : (i % CHART_COLORS.length)], borderRadius: [4, 4, 0, 0] },
      })),
    }
  }, [ind, meta])
}
