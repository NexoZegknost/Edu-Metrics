import { useQuery, useSuspenseQuery } from '@tanstack/react-query'
import { useMemo, useState, type ReactNode } from 'react'
import { indicatorQueries } from '@/entities/indicator'
import {
  boxplotOption,
  correlationHeatmapOption,
  cvLabel,
  dumbbellOption,
  effectSizeLabel,
  fmt,
  forecastOption,
  forestOption,
  formatP,
  funnelOption,
  gapOption,
  histogramOption,
  probabilityLabel,
  probabilityOption,
  progressGaugeOption,
  qqOption,
  radarOption,
  rankingOption,
  scatterOption,
  significanceLabel,
  skewLabel,
  stackedBarOption,
  statsQueries,
  statusHeatmapOption,
  waterfallOption,
  type CellStatus,
  type Count,
} from '@/entities/stats'
import { cn } from '@/shared/lib/cn'
import { Badge } from '@/shared/ui/badge'
import { Button } from '@/shared/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/shared/ui/card'
import { EChart } from '@/shared/ui/echart'
import { PageHeader } from '@/shared/ui/page-header'
import { ErrorState } from '@/shared/ui/state'
import { formatCounts, parseCounts } from './csv'
import {
  communeLabels,
  rng,
  sampleBenchmarks,
  sampleCommuneCounts,
  sampleCorrelationVariables,
  sampleGrades,
  sampleRadar,
  sampleSeries,
} from './sampleData'

const TABS = [
  { id: 'overview', label: 'Toàn cảnh' },
  { id: 'describe', label: 'Thống kê mô tả' },
  { id: 'compare', label: 'So sánh đơn vị' },
  { id: 'forecast', label: 'Xu hướng và dự báo' },
  { id: 'correlation', label: 'Tương quan' },
] as const
type TabId = (typeof TABS)[number]['id']

const SOURCE = 'Nguồn: dữ liệu mẫu minh họa'

export function StatisticsPage() {
  const [tab, setTab] = useState<TabId>('overview')
  const [confidence, setConfidence] = useState(0.95)
  const sample = useMemo(() => sampleCommuneCounts(), [])
  const [text, setText] = useState(() => formatCounts(sample.after))
  const parsed = useMemo(() => parseCounts(text), [text])

  return (
    <>
      <PageHeader
        title="Phân tích thống kê"
        description={
          <span className="flex flex-wrap items-center gap-2">
            Thống kê mô tả, thống kê suy diễn và dự báo khả năng đạt chỉ tiêu
            <Badge variant="equivalent">Đang dùng dữ liệu mẫu</Badge>
          </span>
        }
        actions={
          <label className="flex items-center gap-2 text-sm">
            Mức tin cậy
            <select className="h-9 rounded-md border bg-background px-2" value={confidence} onChange={(e) => setConfidence(Number(e.target.value))}>
              <option value={0.9}>90%</option>
              <option value={0.95}>95%</option>
              <option value={0.99}>99%</option>
            </select>
          </label>
        }
      />
      <nav className="mb-6 flex flex-wrap gap-2" aria-label="Phần phân tích">
        {TABS.map((t) => (
          <Button key={t.id} variant={tab === t.id ? 'default' : 'outline'} size="sm" onClick={() => setTab(t.id)} aria-pressed={tab === t.id}>
            {t.label}
          </Button>
        ))}
      </nav>
      {(tab === 'describe' || tab === 'compare') && (
        <DataInput text={text} onChange={setText} errors={parsed.errors} onReset={() => setText(formatCounts(sample.after))} />
      )}
      {tab === 'overview' && <OverviewSection />}
      {tab === 'describe' && <DescribeSection units={parsed.units} confidence={confidence} />}
      {tab === 'compare' && <CompareSection units={parsed.units} before={sample.before} confidence={confidence} />}
      {tab === 'forecast' && <ForecastSection confidence={confidence} />}
      {tab === 'correlation' && <CorrelationSection confidence={confidence} />}
    </>
  )
}

// ---------------------------------------------------------------------------------------------

function DataInput({ text, onChange, errors, onReset }: { text: string; onChange: (s: string) => void; errors: string[]; onReset: () => void }) {
  const [open, setOpen] = useState(false)
  return (
    <Card className="mb-4 gap-3 py-4">
      <CardHeader className="flex flex-wrap items-center justify-between gap-2">
        <div>
          <CardTitle>Dữ liệu theo đơn vị</CardTitle>
          <CardDescription>Mỗi dòng: tên đơn vị, tử số, mẫu số. Có thể dán trực tiếp từ Excel.</CardDescription>
        </div>
        <div className="flex gap-2">
          <Button variant="outline" size="sm" onClick={() => setOpen((v) => !v)}>
            {open ? 'Thu gọn' : 'Sửa dữ liệu'}
          </Button>
          <Button variant="ghost" size="sm" onClick={onReset}>
            Khôi phục dữ liệu mẫu
          </Button>
        </div>
      </CardHeader>
      {open && (
        <CardContent>
          <textarea
            className="h-48 w-full rounded-md border bg-background p-2 font-mono text-xs"
            value={text}
            onChange={(e) => onChange(e.target.value)}
            spellCheck={false}
            aria-label="Dữ liệu theo đơn vị"
          />
        </CardContent>
      )}
      {errors.length > 0 && (
        <CardContent>
          <ul role="alert" className="list-disc pl-5 text-sm text-destructive">
            {errors.slice(0, 5).map((e) => (
              <li key={e}>{e}</li>
            ))}
          </ul>
        </CardContent>
      )}
    </Card>
  )
}

function Section({ title, description, children, className }: { title: string; description?: ReactNode; children: ReactNode; className?: string }) {
  return (
    <Card className={cn('gap-4', className)}>
      <CardHeader>
        <CardTitle>{title}</CardTitle>
        {description ? <CardDescription>{description}</CardDescription> : null}
      </CardHeader>
      <CardContent className="grid gap-4">{children}</CardContent>
    </Card>
  )
}

/** Nhận xét tự động bằng lời, đặt dưới biểu đồ. */
function Finding({ children }: { children: ReactNode }) {
  return <div className="rounded-lg border-l-4 border-[#1f4e79] bg-muted/50 px-4 py-3 text-sm leading-relaxed">{children}</div>
}

function Stat({ label, value, hint }: { label: string; value: string; hint?: string }) {
  return (
    <div className="rounded-lg border p-3">
      <p className="text-xs text-muted-foreground">{label}</p>
      <p className="text-xl font-semibold tabular-nums">{value}</p>
      {hint ? <p className="text-xs text-muted-foreground">{hint}</p> : null}
    </div>
  )
}

function Loading() {
  return <p className="py-8 text-center text-sm text-muted-foreground">Đang tính toán…</p>
}

const rates = (units: Count[]) => units.map((u) => (u.numerator / u.denominator) * 100)

// ---------------------------------------------------------------------------------------------
// Toàn cảnh
// ---------------------------------------------------------------------------------------------

function OverviewSection() {
  const { data: groups } = useSuspenseQuery(indicatorQueries.groups())
  const { data: indicators } = useSuspenseQuery(indicatorQueries.list())
  const cells = useMemo(() => {
    const r = rng(3)
    const statuses: CellStatus[] = ['met', 'met', 'met', 'equivalent', 'unmet', 'none']
    return indicators.map((i) => ({ code: i.code, group: i.group, label: i.name, status: statuses[Math.floor(r() * statuses.length)] ?? 'none' }))
  }, [indicators])
  const judged = cells.filter((c) => c.status !== 'none')
  const met = judged.filter((c) => c.status === 'met').length
  return (
    <div className="grid gap-4 lg:grid-cols-2">
      <Section title="Tiến độ đạt chỉ tiêu năm" description="Tỷ lệ chỉ số đạt trên số chỉ số đã có chỉ tiêu và số liệu">
        <EChart option={progressGaugeOption(met, judged.length)} title="Tỷ lệ chỉ số đạt chỉ tiêu năm" subtitle={SOURCE} className="h-96" />
      </Section>
      <Section title="So sánh theo nhóm tiêu chí">
        <EChart option={radarOption(sampleRadar.axes, sampleRadar.series)} title="Tỷ lệ chỉ số đạt theo nhóm (%)" subtitle={SOURCE} className="h-96" />
      </Section>
      <Section title={`Bản đồ trạng thái ${indicators.length} chỉ số`} className="lg:col-span-2" description="Mỗi ô là một chỉ số; rê chuột để xem tên chỉ số">
        <EChart option={statusHeatmapOption(groups, cells)} title="Trạng thái các chỉ số theo nhóm" subtitle={SOURCE} className="h-[420px]" />
      </Section>
      <Section title="Khoảng cách với ĐBSCL và cả nước" className="lg:col-span-2" description="Chỉ số nghịch đã đổi dấu: G dương luôn có nghĩa là tốt hơn">
        <div className="grid gap-4 xl:grid-cols-2">
          <EChart option={dumbbellOption(sampleBenchmarks.filter((r) => !r.inverse))} title="Giá trị của tỉnh so với bình quân vùng và cả nước" subtitle={SOURCE} className="h-[420px]" />
          <EChart option={gapOption(sampleBenchmarks)} title="Khoảng cách G (điểm %)" subtitle={SOURCE} className="h-[420px]" />
        </div>
      </Section>
      <Section title="Cơ cấu theo cấp học" className="lg:col-span-2">
        <EChart option={stackedBarOption(sampleGrades.levels, sampleGrades.series)} title="Tỷ lệ xếp loại học tập theo cấp học (%)" subtitle={SOURCE} />
      </Section>
    </div>
  )
}

// ---------------------------------------------------------------------------------------------
// Thống kê mô tả
// ---------------------------------------------------------------------------------------------

function DescribeSection({ units, confidence }: { units: Count[]; confidence: number }) {
  const values = useMemo(() => rates(units), [units])
  const labels = useMemo(() => units.map((u) => u.label ?? ''), [units])
  const weights = useMemo(() => units.map((u) => u.denominator), [units])
  const q = useQuery({ ...statsQueries.describe({ values, weights, labels, confidence }), enabled: values.length > 0 })
  if (!values.length) return <Finding>Chưa có dữ liệu hợp lệ.</Finding>
  if (q.error) return <ErrorState error={q.error} />
  if (!q.data) return <Loading />
  const d = q.data
  const s = d.summary
  return (
    <div className="grid gap-4">
      <div className="grid grid-cols-2 gap-3 md:grid-cols-4 xl:grid-cols-8">
        <Stat label="Số đơn vị" value={fmt(s.n, 0)} />
        <Stat label="Trung bình cộng" value={`${fmt(s.mean)}%`} hint={d.mean_ci ? `KTC ${fmt(confidence * 100, 0)}%: ${fmt(d.mean_ci.lower)}–${fmt(d.mean_ci.upper)}` : undefined} />
        <Stat label="Trung bình theo quy mô" value={`${fmt(d.weighted_mean)}%`} hint="= tỷ lệ chung" />
        <Stat label="Trung vị" value={`${fmt(s.median)}%`} hint={`Q1 ${fmt(s.q1)} · Q3 ${fmt(s.q3)}`} />
        <Stat label="Độ lệch chuẩn" value={fmt(s.std_dev)} hint="điểm %" />
        <Stat label="Hệ số biến thiên" value={`${fmt(s.cv)}%`} hint={cvLabel(s.cv)} />
        <Stat label="Độ lệch (skewness)" value={fmt(s.skewness)} hint={skewLabel(s.skewness)} />
        <Stat label="Ngoại lai" value={fmt(d.outliers.length, 0)} hint={`ngoài [${fmt(d.fences.lower)}; ${fmt(d.fences.upper)}]`} />
      </div>
      <Finding>
        Tỷ lệ trung bình của {s.n} đơn vị là {fmt(s.mean)}% (trung bình theo quy mô {fmt(d.weighted_mean)}%), một nửa số đơn vị đạt từ {fmt(s.median)}% trở lên.
        Mức chênh lệch giữa các đơn vị {cvLabel(s.cv)} (CV = {fmt(s.cv)}%), phân bố {skewLabel(s.skewness)}.{' '}
        {d.outliers.length > 0
          ? `Có ${d.outliers.length} đơn vị ngoại lai: ${d.outliers.map((o) => `${labels[o.index]} (${fmt(o.value)}%)`).join(', ')}; cần kiểm tra số liệu hoặc có giải pháp riêng.`
          : 'Không có đơn vị ngoại lai.'}
      </Finding>
      <div className="grid gap-4 xl:grid-cols-2">
        <Section title="Phân bố">
          <EChart option={histogramOption(d)} title="Biểu đồ tần suất tỷ lệ hoàn thành chương trình theo xã" subtitle={SOURCE} />
        </Section>
        <Section title="Biểu đồ hộp và ngoại lai">
          <EChart option={boxplotOption(values, d, labels)} title="Biểu đồ hộp tỷ lệ theo xã (%)" subtitle={SOURCE} />
        </Section>
        <Section title="Kiểm tra phân phối chuẩn (Q-Q)" description="Điểm bám sát đường thẳng thì khoảng tin cậy t cho trung bình đáng tin cậy">
          <EChart option={qqOption(values, d)} title="Biểu đồ Q-Q chuẩn" subtitle={SOURCE} />
        </Section>
        <Section title="Xếp hạng">
          <EChart option={rankingOption(d)} title="Xếp hạng các xã theo tỷ lệ (%)" subtitle={SOURCE} className="h-[640px]" />
        </Section>
      </div>
    </div>
  )
}

// ---------------------------------------------------------------------------------------------
// So sánh đơn vị
// ---------------------------------------------------------------------------------------------

function CompareSection({ units, before, confidence }: { units: Count[]; before: Count[]; confidence: number }) {
  const [target, setTarget] = useState<number | undefined>(undefined)
  const [adjust, setAdjust] = useState(false)
  const p = useQuery({ ...statsQueries.proportions({ units, target, confidence, adjust_overdispersion: adjust }), enabled: units.length > 0 })
  const total = (list: Count[]) => list.reduce((a, u) => ({ numerator: a.numerator + u.numerator, denominator: a.denominator + u.denominator }), { numerator: 0, denominator: 0 })
  const cmp = useQuery({
    ...statsQueries.compareProportions({ a: { label: '2025', ...total(units) }, b: { label: '2024', ...total(before) }, confidence }),
    enabled: units.length > 0,
  })
  const contrib = useQuery({ ...statsQueries.contributions({ before, after: units }), enabled: units.length > 0 })
  if (!units.length) return <Finding>Chưa có dữ liệu hợp lệ.</Finding>
  if (p.error) return <ErrorState error={p.error} />
  if (!p.data) return <Loading />
  const f = p.data.funnel
  const low = f.units.filter((u) => u.status.startsWith('below'))
  const high = f.units.filter((u) => u.status.startsWith('above'))
  const h = p.data.homogeneity
  const alpha = 1 - confidence
  return (
    <div className="grid gap-4">
      <div className="flex flex-wrap items-center gap-4 text-sm">
        <label className="flex items-center gap-2">
          Tỷ lệ tham chiếu
          <select className="h-9 rounded-md border bg-background px-2" value={target ?? ''} onChange={(e) => setTarget(e.target.value ? Number(e.target.value) : undefined)}>
            <option value="">Tỷ lệ chung của tỉnh</option>
            <option value={90}>Chỉ tiêu 90%</option>
            <option value={95}>Chỉ tiêu 95%</option>
          </select>
        </label>
        <label className="flex items-center gap-2">
          <input type="checkbox" checked={adjust} onChange={(e) => setAdjust(e.target.checked)} />
          Hiệu chỉnh phân tán quá mức
        </label>
      </div>
      <Finding>
        {h ? (
          <>
            Kiểm định khi bình phương: χ² = {fmt(h.statistic)}, df = {fmt(h.df, 0)}, p = {formatP(h.p_value)}; khác biệt giữa các đơn vị {significanceLabel(h.p_value, alpha)} (Cramér V = {fmt(h.cramers_v, 3)}).{' '}
          </>
        ) : null}
        So với tham chiếu {fmt(f.target)}%, có {low.length} đơn vị thấp bất thường{low.length ? ` (${low.map((u) => u.label).join(', ')})` : ''} và {high.length} đơn vị cao bất thường
        {high.length ? ` (${high.map((u) => u.label).join(', ')})` : ''}. Các đơn vị còn lại chênh lệch trong phạm vi dao động ngẫu nhiên theo quy mô, không nên kết luận tốt hay kém.
        {f.overdispersed ? ` Hệ số phân tán φ = ${fmt(f.dispersion)} > 1: chênh lệch giữa các xã lớn hơn mức ngẫu nhiên, có yếu tố hệ thống.` : ''}
      </Finding>
      <div className="grid gap-4 xl:grid-cols-2">
        <Section title="Biểu đồ phễu" description="Đơn vị nhỏ dao động mạnh hơn; chỉ đơn vị nằm ngoài phễu mới thực sự khác biệt">
          <EChart option={funnelOption(f)} title="Biểu đồ phễu tỷ lệ theo quy mô xã" subtitle={SOURCE} className="h-[480px]" />
        </Section>
        <Section title="Khoảng tin cậy theo đơn vị (forest plot)">
          <EChart option={forestOption(f.units, f.target, target)} title="Tỷ lệ và khoảng tin cậy 95% theo xã" subtitle={SOURCE} className="h-[640px]" />
        </Section>
      </div>
      <div className="grid gap-4 xl:grid-cols-2">
        <Section title="Thay đổi so với năm trước" description="Kiểm định z hai tỷ lệ, khoảng tin cậy Newcombe cho hiệu số">
          {cmp.data ? (
            <>
            <EChart
              option={forestOption(
                [
                  { label: 'Năm 2025', ...total(units), rate: cmp.data.rate1, ci: cmp.data.ci1, z: 0, status: 'within', rank: 1 },
                  { label: 'Năm 2024', ...total(before), rate: cmp.data.rate2, ci: cmp.data.ci2, z: 0, status: 'within', rank: 2 },
                ],
                cmp.data.rate2,
                target,
              )}
              title="Tỷ lệ chung hai năm và khoảng tin cậy 95%"
              subtitle={SOURCE}
              className="h-64"
            />
            <Finding>
              Tỷ lệ chung năm 2025 là {fmt(cmp.data.rate1)}% so với {fmt(cmp.data.rate2)}% năm 2024, chênh {fmt(cmp.data.difference_pp)} điểm % (KTC {fmt(confidence * 100, 0)}%:{' '}
              {fmt(cmp.data.difference_ci.lower)} đến {fmt(cmp.data.difference_ci.upper)}). z = {fmt(cmp.data.test.statistic)}, p = {formatP(cmp.data.test.p_value)}: thay đổi{' '}
              {significanceLabel(cmp.data.test.p_value, alpha)}, cỡ hiệu ứng {effectSizeLabel(cmp.data.cohen_h)} (Cohen h = {fmt(cmp.data.cohen_h, 3)}).
            </Finding>
            </>
          ) : (
            <Loading />
          )}
        </Section>
        <Section title="Đóng góp của từng xã vào thay đổi tỷ lệ chung">
          {contrib.data ? (
            <EChart option={waterfallOption(contrib.data, { before: 'Năm 2024', after: 'Năm 2025' })} title="Đóng góp của các xã vào thay đổi tỷ lệ chung (điểm %)" subtitle={SOURCE} className="h-[440px]" />
          ) : (
            <Loading />
          )}
        </Section>
      </div>
    </div>
  )
}

// ---------------------------------------------------------------------------------------------
// Xu hướng và dự báo
// ---------------------------------------------------------------------------------------------

function ForecastSection({ confidence }: { confidence: number }) {
  const [which, setWhich] = useState<keyof typeof sampleSeries>('positive')
  const series = sampleSeries[which]
  const horizon = [2026, 2027, 2028, 2029, 2030]
  const q = useQuery(
    statsQueries.forecast({
      points: [...series.points],
      horizon,
      scale: 'logit',
      target: series.target,
      direction: series.inverse ? 'inverse' : 'positive',
      confidence,
    }),
  )
  const fc = q.data
  return (
    <div className="grid gap-4">
      <div className="flex flex-wrap gap-2">
        {(Object.keys(sampleSeries) as (keyof typeof sampleSeries)[]).map((k) => (
          <Button key={k} variant={which === k ? 'secondary' : 'ghost'} size="sm" onClick={() => setWhich(k)}>
            {sampleSeries[k].name}
          </Button>
        ))}
      </div>
      {q.error ? <ErrorState error={q.error} /> : null}
      {!fc ? (
        <Loading />
      ) : (
        <>
          <Finding>
            Giai đoạn {series.points[0]?.x}–{series.points[series.points.length - 1]?.x}, kiểm định Mann–Kendall cho thấy xu hướng <b>{fc.trend.trend}</b> (τ = {fmt(fc.trend.tau, 2)}, p = {formatP(fc.trend.test.p_value)}),
            mỗi năm thay đổi khoảng {fmt(fc.trend.sen_slope, 2)} điểm % (độ dốc Sen). Đường xu hướng giải thích {fmt(fc.fit.r_squared * 100, 0)}% biến động.{' '}
            {fc.points
              .filter((p) => p.x === 2027 || p.x === 2030)
              .map((p) =>
                p.prob_meet_target != null
                  ? `Năm ${p.x}: dự báo ${fmt(p.value)}% (khoảng dự báo ${fmt(p.prediction.lower)}–${fmt(p.prediction.upper)}%), ${probabilityLabel(p.prob_meet_target)} chỉ tiêu (xác suất ${fmt(p.prob_meet_target * 100, 0)}%).`
                  : '',
              )
              .join(' ')}
            {fc.reach_x != null
              ? ` Nếu giữ nhịp độ hiện nay, đường xu hướng chạm chỉ tiêu ${fmt(series.target)}% vào khoảng năm ${Math.ceil(fc.reach_x)}.`
              : ' Theo xu hướng hiện nay, chưa thấy thời điểm đạt chỉ tiêu.'}
          </Finding>
          <div className="grid gap-4 xl:grid-cols-3">
            <Section title="Xu hướng và dự báo đến 2030" className="xl:col-span-2" description="Dự báo trên thang logit để giá trị luôn nằm trong 0–100%; dải nhạt là khoảng dự báo cho một năm cụ thể">
              <EChart option={forecastOption([...series.points], fc, series.target)} title={`${series.name}: thực tế và dự báo đến năm 2030`} subtitle={SOURCE} className="h-[440px]" />
            </Section>
            <Section title="Khả năng đạt chỉ tiêu">
              <EChart option={probabilityOption(fc)} title="Xác suất đạt chỉ tiêu theo năm (%)" subtitle={SOURCE} className="h-[440px]" />
            </Section>
          </div>
          <p className="text-xs text-muted-foreground">
            Chuỗi chỉ có {series.points.length} năm nên khoảng dự báo rộng là đúng bản chất; xác suất được tính từ phân phối dự báo Student t (df = {fc.fit.df}), giả định xu hướng giữ nguyên.
          </p>
        </>
      )}
    </div>
  )
}

// ---------------------------------------------------------------------------------------------
// Tương quan
// ---------------------------------------------------------------------------------------------

function CorrelationSection({ confidence }: { confidence: number }) {
  const vars = useMemo(() => sampleCorrelationVariables(), [])
  const [method, setMethod] = useState<'pearson' | 'spearman'>('pearson')
  const [pair, setPair] = useState<[number, number]>([0, 1])
  const matrix = useQuery(statsQueries.correlationMatrix({ variables: vars, method }))
  const xv = vars[pair[0]]
  const yv = vars[pair[1]]
  const corr = useQuery({ ...statsQueries.correlation({ x: xv?.values ?? [], y: yv?.values ?? [], confidence }), enabled: !!xv && !!yv })
  const c = corr.data
  const alpha = 1 - confidence
  return (
    <div className="grid gap-4">
      <div className="flex flex-wrap items-center gap-4 text-sm">
        <label className="flex items-center gap-2">
          Hệ số
          <select className="h-9 rounded-md border bg-background px-2" value={method} onChange={(e) => setMethod(e.target.value as 'pearson' | 'spearman')}>
            <option value="pearson">Pearson (tuyến tính)</option>
            <option value="spearman">Spearman (theo hạng, vững với ngoại lai)</option>
          </select>
        </label>
        {(['x', 'y'] as const).map((axis, k) => (
          <label key={axis} className="flex items-center gap-2">
            Trục {axis.toUpperCase()}
            <select
              className="h-9 rounded-md border bg-background px-2"
              value={pair[k]}
              onChange={(e) => setPair((p) => (k === 0 ? [Number(e.target.value), p[1]] : [p[0], Number(e.target.value)]))}
            >
              {vars.map((v, i) => (
                <option key={v.name} value={i}>
                  {v.name}
                </option>
              ))}
            </select>
          </label>
        ))}
      </div>
      {c && xv && yv ? (
        <Finding>
          Giữa “{xv.name}” và “{yv.name}”: r = {fmt(c.pearson.r, 3)} (tương quan {c.pearson.strength}){c.pearson.ci ? `, KTC 95%: ${fmt(c.pearson.ci.lower, 2)} đến ${fmt(c.pearson.ci.upper, 2)}` : ''}; p ={' '}
          {formatP(c.pearson.test.p_value)}, {significanceLabel(c.pearson.test.p_value, alpha)}. Spearman ρ = {fmt(c.spearman.r, 3)}. Theo đường hồi quy, mỗi đơn vị tăng của trục X đi kèm thay đổi {fmt(c.fit.slope, 3)} ở trục Y
          (KTC: {fmt(c.fit.slope_ci.lower, 3)} đến {fmt(c.fit.slope_ci.upper, 3)}). Tương quan không chứng minh quan hệ nhân quả.
        </Finding>
      ) : null}
      <div className="grid gap-4 xl:grid-cols-2">
        <Section title="Ma trận tương quan" description="* q < 0,05; ** q < 0,01 sau hiệu chỉnh Benjamini–Hochberg cho nhiều cặp">
          {matrix.error ? <ErrorState error={matrix.error} /> : matrix.data ? <EChart option={correlationHeatmapOption(matrix.data)} title="Ma trận tương quan giữa các chỉ số theo xã" subtitle={SOURCE} className="h-[520px]" /> : <Loading />}
        </Section>
        <Section title="Tán xạ và đường hồi quy">
          {c && xv && yv ? (
            <EChart option={scatterOption(xv.values, yv.values, communeLabels, c.fit, { x: xv.name, y: yv.name })} title={`${yv.name} theo ${xv.name}`} subtitle={SOURCE} className="h-[520px]" />
          ) : (
            <Loading />
          )}
        </Section>
      </div>
    </div>
  )
}
