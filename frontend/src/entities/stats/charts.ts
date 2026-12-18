/**
 * Bộ dựng cấu hình biểu đồ ECharts cho phân tích thống kê, theo phong cách văn bản hành chính:
 * chữ Times New Roman (theme OFFICIAL_THEME), có chú giải, có đường tham chiếu, nhãn tự ẩn khi đè nhau.
 *
 * Mỗi hàm là hàm thuần: nhận kết quả API, trả về option. Tiêu đề do <EChart title=...> thêm vào,
 * nên lưới chừa sẵn khoảng trên cho tiêu đề và khoảng dưới cho chú giải.
 */
import type { EChartOption } from '@/shared/ui/echart-core'
import { OFFICIAL_COLORS, SEMANTIC } from '@/shared/ui/echart-core'
import type { ContributionResult, CorrelationMatrix, DescribeResponse, Forecast, Funnel, FunnelUnit, LinearFit } from './api'
import { qqPoints } from './normal'

const LOCALE = 'vi-VN'
const [NAVY, ORANGE, GREEN, GOLD] = OFFICIAL_COLORS

export function fmt(v: number | null | undefined, digits = 2): string {
  if (v == null || !Number.isFinite(v)) return '—'
  return v.toLocaleString(LOCALE, { maximumFractionDigits: digits })
}

function signed(v: number, digits = 2): string {
  return `${v > 0 ? '+' : v < 0 ? '−' : ''}${fmt(Math.abs(v), digits)}`
}

/** Lưới chuẩn: chừa chỗ cho tiêu đề (trên) và chú giải (dưới) để không đè chữ. */
const GRID = { left: 24, right: 40, top: 92, bottom: 100, containLabel: true }

type Axis = 'x' | 'y'

/** Đường tham chiếu (đường nét đứt có nhãn) theo trục. */
function refLine(axis: Axis, value: number | string, label: string, color: string = SEMANTIC.reference, solid = false, position?: string) {
  return {
    [axis === 'x' ? 'xAxis' : 'yAxis']: value,
    name: label,
    lineStyle: { color, type: solid ? 'solid' : 'dashed', width: 1.5 },
    label: { formatter: label, color, position: position ?? (axis === 'x' ? 'end' : 'insideEndTop'), fontSize: 12 },
  }
}

/**
 * Đường tham chiếu dạng chuỗi riêng: mỗi đường có một mục trong chú giải (tên kèm giá trị),
 * nên không cần ghi nhãn trên vùng vẽ và không bao giờ đè lên dữ liệu hay nhãn trục.
 */
function refSeries(lines: ReturnType<typeof refLine>[]) {
  return lines.map((l) => ({
    name: l.name,
    type: 'line',
    data: [],
    symbol: 'none',
    lineStyle: l.lineStyle,
    itemStyle: { color: l.lineStyle.color },
    markLine: { symbol: 'none', silent: true, animation: false, data: [{ ...l, label: { show: false } }] },
  }))
}

const refNames = (lines: { name: string }[]) => lines.map((l) => l.name)

function markLines(lines: object[]) {
  return { symbol: 'none', silent: true, data: lines }
}

// ---------------------------------------------------------------------------------------------
// Thống kê mô tả
// ---------------------------------------------------------------------------------------------

function normalPdf(x: number, mean: number, sd: number) {
  const z = (x - mean) / sd
  return Math.exp(-0.5 * z * z) / (sd * Math.sqrt(2 * Math.PI))
}

/** Biểu đồ tần suất trên trục số thực, kèm đường cong chuẩn tham chiếu và đường trung bình, trung vị, chỉ tiêu. */
export function histogramOption(d: DescribeResponse, unit = '%', target?: number): EChartOption {
  const bins = d.histogram
  const first = bins[0]
  const last = bins[bins.length - 1]
  if (!first || !last) return {}
  const steps: [number, number][] = [[first.lower, 0]]
  for (const b of bins) steps.push([b.lower, b.count])
  steps.push([last.upper, last.count], [last.upper, 0])
  const s = d.summary
  const width = (last.upper - first.lower) / bins.length
  const curve: [number, number][] = []
  if (s.std_dev && s.std_dev > 0 && width > 0) {
    const lo = Math.min(first.lower, s.mean - 3 * s.std_dev)
    const hi = Math.max(last.upper, s.mean + 3 * s.std_dev)
    for (let i = 0; i <= 80; i++) {
      const x = lo + ((hi - lo) * i) / 80
      curve.push([x, s.n * width * normalPdf(x, s.mean, s.std_dev)])
    }
  }
  const lines = [refLine('x', s.mean, `Trung bình ${fmt(s.mean)}`, NAVY), refLine('x', s.median, `Trung vị ${fmt(s.median)}`, GREEN)]
  if (target != null) lines.push(refLine('x', target, `Chỉ tiêu ${fmt(target)}`, SEMANTIC.target, true))
  return {
    grid: GRID,
    legend: { data: ['Số đơn vị', 'Phân phối chuẩn tham chiếu', ...refNames(lines)] },
    tooltip: { trigger: 'axis', valueFormatter: (v: number) => fmt(v, 1) },
    xAxis: { type: 'value', name: `Giá trị (${unit})`, nameLocation: 'middle', nameGap: 30, scale: true },
    yAxis: { type: 'value', name: 'Số đơn vị', minInterval: 1, nameTextStyle: { align: 'left' } },
    series: [
      {
        name: 'Số đơn vị',
        type: 'line',
        step: 'end',
        symbol: 'none',
        data: steps,
        lineStyle: { color: NAVY, width: 1.5 },
        itemStyle: { color: NAVY },
        areaStyle: { color: SEMANTIC.bandStrong },
      },
      { name: 'Phân phối chuẩn tham chiếu', type: 'line', symbol: 'none', smooth: true, data: curve, lineStyle: { color: ORANGE, type: 'dashed', width: 1.5 }, itemStyle: { color: ORANGE } },
      ...refSeries(lines),
    ],
  }
}

/** Biểu đồ hộp: râu đến giá trị xa nhất trong hàng rào Tukey, ngoại lai ghi tên đơn vị. */
export function boxplotOption(values: number[], d: DescribeResponse, labels?: string[], target?: number): EChartOption {
  const inside = values.filter((v) => v >= d.fences.lower && v <= d.fences.upper)
  const low = inside.length ? Math.min(...inside) : d.summary.min
  const high = inside.length ? Math.max(...inside) : d.summary.max
  const s = d.summary
  const lines = [refLine('x', s.mean, `Trung bình ${fmt(s.mean)}`, NAVY)]
  if (target != null) lines.push(refLine('x', target, `Chỉ tiêu ${fmt(target)}`, SEMANTIC.target, true))
  return {
    grid: { ...GRID, left: 24 },
    legend: { data: ['Phân bố (hộp: Q1–Q3, vạch giữa: trung vị)', 'Ngoại lai', ...refNames(lines)] },
    tooltip: { trigger: 'item' },
    xAxis: { type: 'value', scale: true, name: 'Giá trị', nameLocation: 'middle', nameGap: 30 },
    yAxis: { type: 'category', data: [''], axisTick: { show: false } },
    series: [
      {
        name: 'Phân bố (hộp: Q1–Q3, vạch giữa: trung vị)',
        type: 'boxplot',
        boxWidth: [40, 60],
        itemStyle: { color: SEMANTIC.band, borderColor: NAVY, borderWidth: 1.5 },
        data: [[low, s.q1, s.median, s.q3, high]],
        tooltip: {
          formatter: () =>
            [`Nhỏ nhất (trong rào): ${fmt(low)}`, `Q1: ${fmt(s.q1)}`, `Trung vị: ${fmt(s.median)}`, `Q3: ${fmt(s.q3)}`, `Lớn nhất (trong rào): ${fmt(high)}`].join('<br/>'),
        },
      },
      {
        name: 'Ngoại lai',
        type: 'scatter',
        symbolSize: 9,
        itemStyle: { color: SEMANTIC.unmet },
        data: d.outliers.map((o) => ({ value: [o.value, 0], name: labels?.[o.index] ?? `#${o.index + 1}` })),
        label: { show: true, formatter: '{b}', position: 'top', fontSize: 12 },
        labelLayout: { hideOverlap: true },
      },
      ...refSeries(lines),
    ],
  }
}

/** Biểu đồ Q-Q chuẩn: điểm nằm gần đường thẳng thì dữ liệu gần phân phối chuẩn (điều kiện của khoảng t). */
export function qqOption(values: number[], d: DescribeResponse): EChartOption {
  const pts = qqPoints(values)
  const sd = d.summary.std_dev ?? 0
  const zs = pts.map((p) => p[0])
  const zMin = Math.min(...zs)
  const zMax = Math.max(...zs)
  return {
    grid: GRID,
    legend: { data: ['Giá trị quan sát', 'Đường chuẩn lý thuyết'] },
    tooltip: { trigger: 'item', formatter: (p: { value: [number, number] }) => `z = ${fmt(p.value[0])}<br/>Giá trị: ${fmt(p.value[1])}` },
    xAxis: { type: 'value', name: 'Phân vị chuẩn lý thuyết (z)', nameLocation: 'middle', nameGap: 30 },
    yAxis: { type: 'value', name: 'Giá trị quan sát', scale: true, nameTextStyle: { align: 'left' } },
    series: [
      { name: 'Giá trị quan sát', type: 'scatter', symbolSize: 8, itemStyle: { color: NAVY }, data: pts },
      {
        name: 'Đường chuẩn lý thuyết',
        type: 'line',
        symbol: 'none',
        lineStyle: { color: ORANGE, type: 'dashed' },
        itemStyle: { color: ORANGE },
        data: [
          [zMin, d.summary.mean + sd * zMin],
          [zMax, d.summary.mean + sd * zMax],
        ],
      },
    ],
  }
}

/** Cột xếp hạng ngang: cao nhất ở trên, tô màu ngoại lai, đường trung bình và chỉ tiêu. */
export function rankingOption(d: DescribeResponse, target?: number, inverse = false): EChartOption {
  const outlier = new Map(d.outliers.map((o) => [o.index, o.kind]))
  const rows = [...d.ranking].sort((a, b) => a.rank - b.rank)
  const lines = [refLine('x', d.summary.mean, `Trung bình ${fmt(d.summary.mean)}`, NAVY)]
  if (target != null) lines.push(refLine('x', target, `Chỉ tiêu ${fmt(target)}`, SEMANTIC.target, true))
  const colorOf = (i: number) => {
    const k = outlier.get(i)
    if (!k) return NAVY
    const good = (k === 'high') !== inverse
    return good ? SEMANTIC.met : SEMANTIC.unmet
  }
  return {
    grid: { ...GRID, right: 64 },
    legend: { data: refNames(lines) },
    tooltip: { trigger: 'axis', axisPointer: { type: 'shadow' } },
    xAxis: { type: 'value', scale: true, name: 'Giá trị', nameLocation: 'middle', nameGap: 30 },
    yAxis: {
      type: 'category',
      inverse: true,
      data: rows.map((r) => `${fmt(r.rank, 1)}. ${r.label ?? `#${r.index + 1}`}`),
      axisLabel: { interval: 0, width: 160, overflow: 'truncate' },
    },
    series: [
      {
        name: 'Giá trị',
        type: 'bar',
        barMaxWidth: 18,
        data: rows.map((r) => ({ value: r.value, itemStyle: { color: colorOf(r.index) } })),
        label: { show: true, position: 'right', formatter: (p: { value: number }) => fmt(p.value), fontSize: 12 },
      },
      ...refSeries(lines),
    ],
  }
}

// ---------------------------------------------------------------------------------------------
// So sánh đơn vị: phễu, khoảng tin cậy (forest)
// ---------------------------------------------------------------------------------------------

const FUNNEL_GROUPS: { status: FunnelUnit['status'][]; name: string; color: string }[] = [
  { status: ['within'], name: 'Trong giới hạn 95%', color: NAVY },
  { status: ['above_95', 'above_998'], name: 'Cao bất thường', color: SEMANTIC.met },
  { status: ['below_95', 'below_998'], name: 'Thấp bất thường', color: SEMANTIC.unmet },
]

/** Biểu đồ phễu: đơn vị nằm ngoài giới hạn mới thực sự khác biệt, không phải do quy mô nhỏ. */
export function funnelOption(f: Funnel, inverse = false): EChartOption {
  const lim = (key: 'lower95' | 'upper95' | 'lower998' | 'upper998') => f.curve.map((c) => [c.n, c[key]])
  const limitStyle = (dashed: boolean) => ({ type: 'line', symbol: 'none', smooth: true, lineStyle: { color: SEMANTIC.reference, type: dashed ? 'dashed' : 'solid', width: 1.2 }, itemStyle: { color: SEMANTIC.reference } })
  const groups = FUNNEL_GROUPS.map((g) => ({
    ...g,
    // Với chỉ số nghịch, "cao" là xấu: đổi màu cho đúng nghĩa.
    color: inverse && g.color !== NAVY ? (g.color === SEMANTIC.met ? SEMANTIC.unmet : SEMANTIC.met) : g.color,
  }))
  const lines = [refLine('y', f.target, `Tham chiếu ${fmt(f.target)}%`, SEMANTIC.target, true)]
  return {
    grid: GRID,
    legend: { data: [...groups.map((g) => g.name), 'Giới hạn 95%', 'Giới hạn 99,8%', ...refNames(lines)] },
    tooltip: {
      trigger: 'item',
      formatter: (p: { seriesType: string; data: { name: string; value: [number, number]; ci?: [number, number] } }) =>
        p.seriesType === 'scatter'
          ? `<b>${p.data.name}</b><br/>Quy mô: ${fmt(p.data.value[0], 0)}<br/>Tỷ lệ: ${fmt(p.data.value[1])}%<br/>KTC 95%: ${fmt(p.data.ci?.[0])} – ${fmt(p.data.ci?.[1])}%`
          : '',
    },
    xAxis: { type: 'log', name: 'Quy mô đơn vị (mẫu số, thang log)', nameLocation: 'middle', nameGap: 30, axisLabel: { formatter: (v: number) => fmt(v, 0) } },
    yAxis: { type: 'value', name: 'Tỷ lệ (%)', scale: true, max: (v: { max: number }) => Math.min(100, Math.ceil(v.max)), min: (v: { min: number }) => Math.max(0, Math.floor(v.min)), nameTextStyle: { align: 'left' } },
    series: [
      { name: 'Giới hạn 95%', ...limitStyle(true), data: lim('lower95') },
      { name: 'Giới hạn 95%', ...limitStyle(true), data: lim('upper95') },
      { name: 'Giới hạn 99,8%', ...limitStyle(false), data: lim('lower998') },
      {
        name: 'Giới hạn 99,8%',
        ...limitStyle(false),
        data: lim('upper998'),
      },
      ...refSeries(lines),
      ...groups.map((g) => ({
        name: g.name,
        type: 'scatter',
        symbolSize: 9,
        itemStyle: { color: g.color, borderColor: '#fff', borderWidth: 0.5 },
        data: f.units
          .filter((u) => g.status.includes(u.status))
          .map((u) => ({ name: u.label, value: [u.denominator, u.rate], ci: [u.ci.lower, u.ci.upper] })),
        label: { show: g.color !== NAVY, formatter: '{b}', position: 'right', fontSize: 12 },
        labelLayout: { hideOverlap: true },
      })),
    ],
  }
}

/** Forest plot: tỷ lệ từng đơn vị kèm khoảng tin cậy Wilson 95%, sắp xếp theo tỷ lệ. */
export function forestOption(units: FunnelUnit[], reference: number, target?: number): EChartOption {
  const rows = [...units].sort((a, b) => b.rate - a.rate)
  const minX = Math.floor(Math.min(...rows.map((r) => r.ci.lower), reference, target ?? Infinity) - 1)
  const maxX = Math.ceil(Math.max(...rows.map((r) => r.ci.upper), reference, target ?? -Infinity) + 1)
  const lines = [refLine('x', reference, `Tham chiếu ${fmt(reference)}%`, SEMANTIC.reference)]
  if (target != null) lines.push(refLine('x', target, `Chỉ tiêu ${fmt(target)}%`, SEMANTIC.target, true))
  return {
    grid: { ...GRID, right: 48 },
    legend: { data: ['Tỷ lệ', 'Khoảng tin cậy 95% (Wilson)', ...refNames(lines)] },
    tooltip: {
      trigger: 'axis',
      axisPointer: { type: 'shadow' },
      formatter: (ps: { dataIndex: number }[]) => {
        const r = rows[ps[0]?.dataIndex ?? 0]
        return r ? `<b>${r.label}</b><br/>Tỷ lệ: ${fmt(r.rate)}% (${fmt(r.numerator, 0)}/${fmt(r.denominator, 0)})<br/>KTC 95%: ${fmt(r.ci.lower)} – ${fmt(r.ci.upper)}%` : ''
      },
    },
    xAxis: { type: 'value', min: Math.max(0, minX), max: Math.min(100, maxX), name: 'Tỷ lệ (%)', nameLocation: 'middle', nameGap: 30 },
    yAxis: { type: 'category', inverse: true, data: rows.map((r) => r.label), axisLabel: { interval: 0, width: 160, overflow: 'truncate' } },
    series: [
      { name: 'ẩn', type: 'bar', stack: 'ci', silent: true, itemStyle: { color: 'transparent' }, data: rows.map((r) => r.ci.lower), barWidth: 3, tooltip: { show: false } },
      { name: 'Khoảng tin cậy 95% (Wilson)', type: 'bar', stack: 'ci', barWidth: 3, itemStyle: { color: SEMANTIC.reference }, data: rows.map((r) => r.ci.upper - r.ci.lower) },
      {
        name: 'Tỷ lệ',
        type: 'scatter',
        symbol: 'rect',
        symbolSize: 10,
        itemStyle: { color: NAVY },
        data: rows.map((r, i) => [r.rate, i]),
      },
      ...refSeries(lines),
    ],
  }
}

// ---------------------------------------------------------------------------------------------
// Xu hướng và dự báo
// ---------------------------------------------------------------------------------------------

/** Xu hướng nhiều năm kèm dải tin cậy, dải dự báo và đường chỉ tiêu. */
export function forecastOption(observed: { x: number; y: number }[], fc: Forecast, target?: number, unit = '%'): EChartOption {
  const all = [...fc.fitted, ...fc.points].sort((a, b) => a.x - b.x)
  const years = all.map((p) => String(p.x))
  const obs = new Map(observed.map((p) => [String(p.x), p.y]))
  const lastObs = Math.max(...observed.map((p) => p.x))
  const lines = [refLine('x', String(lastObs), `Năm cuối có số liệu (${lastObs})`, SEMANTIC.reference)]
  if (target != null) lines.push(refLine('y', target, `Chỉ tiêu ${fmt(target)}${unit}`, SEMANTIC.target, true))
  return {
    grid: GRID,
    legend: { data: ['Thực tế', 'Xu hướng và dự báo', 'Khoảng tin cậy 95% của xu hướng', 'Khoảng dự báo 95%', ...refNames(lines)] },
    tooltip: {
      trigger: 'axis',
      formatter: (ps: { dataIndex: number }[]) => {
        const p = all[ps[0]?.dataIndex ?? 0]
        if (!p) return ''
        const o = obs.get(String(p.x))
        return [
          `<b>Năm ${p.x}</b>`,
          o != null ? `Thực tế: ${fmt(o)}${unit}` : null,
          `Xu hướng: ${fmt(p.value)}${unit}`,
          `KTC 95%: ${fmt(p.confidence.lower)} – ${fmt(p.confidence.upper)}${unit}`,
          `Khoảng dự báo: ${fmt(p.prediction.lower)} – ${fmt(p.prediction.upper)}${unit}`,
          p.prob_meet_target != null ? `Xác suất đạt chỉ tiêu: ${fmt(p.prob_meet_target * 100, 0)}%` : null,
        ]
          .filter(Boolean)
          .join('<br/>')
      },
    },
    xAxis: { type: 'category', boundaryGap: false, data: years, name: 'Năm', nameLocation: 'middle', nameGap: 30 },
    yAxis: { type: 'value', scale: true, name: `Giá trị (${unit})`, nameTextStyle: { align: 'left' } },
    series: [
      { name: 'pi-base', type: 'line', stack: 'pi', symbol: 'none', lineStyle: { opacity: 0 }, data: all.map((p) => p.prediction.lower), tooltip: { show: false } },
      {
        name: 'Khoảng dự báo 95%',
        type: 'line',
        stack: 'pi',
        symbol: 'none',
        lineStyle: { opacity: 0 },
        itemStyle: { color: SEMANTIC.band },
        areaStyle: { color: SEMANTIC.band },
        data: all.map((p) => p.prediction.upper - p.prediction.lower),
      },
      { name: 'ci-base', type: 'line', stack: 'ci', symbol: 'none', lineStyle: { opacity: 0 }, data: all.map((p) => p.confidence.lower), tooltip: { show: false } },
      {
        name: 'Khoảng tin cậy 95% của xu hướng',
        type: 'line',
        stack: 'ci',
        symbol: 'none',
        lineStyle: { opacity: 0 },
        itemStyle: { color: SEMANTIC.bandStrong },
        areaStyle: { color: SEMANTIC.bandStrong },
        data: all.map((p) => p.confidence.upper - p.confidence.lower),
      },
      {
        name: 'Xu hướng và dự báo',
        type: 'line',
        symbol: 'none',
        lineStyle: { color: ORANGE, type: 'dashed', width: 2 },
        itemStyle: { color: ORANGE },
        data: all.map((p) => p.value),
      },
      {
        name: 'Thực tế',
        type: 'line',
        symbolSize: 8,
        lineStyle: { color: NAVY, width: 2.5 },
        itemStyle: { color: NAVY },
        data: all.map((p) => obs.get(String(p.x)) ?? null),
        label: { show: true, position: 'top', formatter: (p: { value: number | null }) => (p.value == null ? '' : fmt(p.value, 1)), fontSize: 12 },
        labelLayout: { hideOverlap: true },
      },
      ...refSeries(lines),
    ],
  }
}

/** Xác suất đạt chỉ tiêu theo từng năm dự báo, kèm đường 50% và 90%. */
export function probabilityOption(fc: Forecast): EChartOption {
  const pts = fc.points.filter((p) => p.prob_meet_target != null)
  const lines = [refLine('y', 50, 'Mốc 50%: khó đoán', SEMANTIC.reference), refLine('y', 90, 'Mốc 90%: gần như chắc chắn', SEMANTIC.met)]
  const color = (p: number) => (p >= 0.7 ? SEMANTIC.met : p >= 0.3 ? SEMANTIC.equivalent : SEMANTIC.unmet)
  return {
    grid: GRID,
    legend: { data: ['Xác suất đạt chỉ tiêu', ...refNames(lines)] },
    tooltip: { trigger: 'axis', valueFormatter: (v: number) => `${fmt(v, 0)}%` },
    xAxis: { type: 'category', data: pts.map((p) => String(p.x)), name: 'Năm', nameLocation: 'middle', nameGap: 30 },
    yAxis: { type: 'value', min: 0, max: 100, name: 'Xác suất (%)', nameTextStyle: { align: 'left' } },
    series: [
      {
        name: 'Xác suất đạt chỉ tiêu',
        type: 'bar',
        barMaxWidth: 48,
        itemStyle: { color: NAVY },
        data: pts.map((p) => ({ value: (p.prob_meet_target ?? 0) * 100, itemStyle: { color: color(p.prob_meet_target ?? 0) } })),
        label: { show: true, position: 'top', formatter: (p: { value: number }) => `${fmt(p.value, 0)}%`, fontSize: 12 },
      },
      ...refSeries(lines),
    ],
  }
}

// ---------------------------------------------------------------------------------------------
// Tương quan
// ---------------------------------------------------------------------------------------------

/** Tán xạ hai chỉ số theo đơn vị, kèm đường hồi quy và phương trình. */
export function scatterOption(x: number[], y: number[], labels: string[], fit: LinearFit, names: { x: string; y: string }): EChartOption {
  const xMin = Math.min(...x)
  const xMax = Math.max(...x)
  const eq = `y = ${fmt(fit.intercept)} ${fit.slope >= 0 ? '+' : '−'} ${fmt(Math.abs(fit.slope), 3)}·x  (R² = ${fmt(fit.r_squared, 3)})`
  return {
    grid: GRID,
    legend: { data: ['Đơn vị', `Đường hồi quy: ${eq}`] },
    tooltip: { trigger: 'item', formatter: (p: { name: string; value: [number, number] }) => `<b>${p.name}</b><br/>${names.x}: ${fmt(p.value[0])}<br/>${names.y}: ${fmt(p.value[1])}` },
    xAxis: { type: 'value', scale: true, name: names.x, nameLocation: 'middle', nameGap: 30 },
    yAxis: { type: 'value', scale: true, name: names.y, nameTextStyle: { align: 'left' } },
    series: [
      {
        name: 'Đơn vị',
        type: 'scatter',
        symbolSize: 9,
        itemStyle: { color: NAVY },
        data: x.map((v, i) => ({ name: labels[i] ?? '', value: [v, y[i]] })),
        label: { show: true, formatter: '{b}', position: 'right', fontSize: 11, color: '#404040' },
        labelLayout: { hideOverlap: true },
      },
      {
        name: `Đường hồi quy: ${eq}`,
        type: 'line',
        symbol: 'none',
        lineStyle: { color: ORANGE, width: 2 },
        itemStyle: { color: ORANGE },
        data: [
          [xMin, fit.intercept + fit.slope * xMin],
          [xMax, fit.intercept + fit.slope * xMax],
        ],
      },
    ],
  }
}

/** Ma trận tương quan dạng bảng nhiệt; dấu * khi q < 0,05, ** khi q < 0,01 (đã hiệu chỉnh so sánh bội). */
export function correlationHeatmapOption(m: CorrelationMatrix): EChartOption {
  const data: [number, number, number][] = []
  m.r.forEach((row, i) => row.forEach((r, j) => data.push([j, i, r])))
  const star = (i: number, j: number) => {
    if (i === j) return ''
    const q = m.q[i]?.[j] ?? 1
    return q < 0.01 ? '**' : q < 0.05 ? '*' : ''
  }
  return {
    grid: { ...GRID, bottom: 96 },
    tooltip: {
      trigger: 'item',
      formatter: (p: { value: [number, number, number] }) => {
        const [j, i, r] = p.value
        return `${m.names[i]} × ${m.names[j]}<br/>r = ${fmt(r, 3)}<br/>p = ${fmt(m.p[i]?.[j], 4)}, q = ${fmt(m.q[i]?.[j], 4)}`
      },
    },
    xAxis: { type: 'category', data: m.names, axisLabel: { interval: 0, rotate: 30, width: 140, overflow: 'truncate' }, splitArea: { show: true } },
    yAxis: { type: 'category', data: m.names, inverse: true, axisLabel: { interval: 0, width: 140, overflow: 'truncate' }, splitArea: { show: true } },
    visualMap: {
      min: -1,
      max: 1,
      calculable: false,
      orient: 'horizontal',
      left: 'center',
      bottom: 0,
      text: ['Thuận (+1)', 'Nghịch (−1)'],
      inRange: { color: [ORANGE, '#f7f7f7', NAVY] },
      textStyle: { fontSize: 12 },
    },
    series: [
      {
        name: `Hệ số tương quan ${m.method}`,
        type: 'heatmap',
        data,
        label: {
          show: true,
          fontSize: 12,
          formatter: (p: { value: [number, number, number] }) => `${fmt(p.value[2], 2)}${star(p.value[1], p.value[0])}`,
        },
        itemStyle: { borderColor: '#fff', borderWidth: 1 },
      },
    ],
  }
}

// ---------------------------------------------------------------------------------------------
// So sánh với ĐBSCL, cả nước; đóng góp từng đơn vị
// ---------------------------------------------------------------------------------------------

export interface BenchmarkRow {
  name: string
  local: number
  region?: number
  national?: number
  inverse?: boolean
}

/** Dumbbell: giá trị của tỉnh so với bình quân ĐBSCL và cả nước trên cùng một hàng. */
export function dumbbellOption(rows: BenchmarkRow[], unit = '%'): EChartOption {
  const lo = Math.min(...rows.map((r) => Math.min(r.local, r.region ?? r.local, r.national ?? r.local)))
  const hi = Math.max(...rows.map((r) => Math.max(r.local, r.region ?? r.local, r.national ?? r.local)))
  const dot = (name: string, color: string, symbol: string, key: 'local' | 'region' | 'national') => ({
    name,
    type: 'scatter',
    symbol,
    symbolSize: key === 'local' ? 13 : 10,
    itemStyle: { color },
    z: key === 'local' ? 5 : 4,
    data: rows.map((r, i) => (r[key] == null ? null : [r[key], i])),
  })
  return {
    grid: { ...GRID, right: 48 },
    legend: { data: ['Tỉnh', 'Bình quân ĐBSCL', 'Bình quân cả nước'] },
    tooltip: {
      trigger: 'axis',
      axisPointer: { type: 'shadow' },
      formatter: (ps: { dataIndex: number }[]) => {
        const r = rows[ps[0]?.dataIndex ?? 0]
        if (!r) return ''
        const g = (ref?: number) => (ref == null ? '—' : `${signed((r.local - ref) * (r.inverse ? -1 : 1))} điểm %`)
        return `<b>${r.name}</b><br/>Tỉnh: ${fmt(r.local)}${unit}<br/>ĐBSCL: ${fmt(r.region)}${unit} (G = ${g(r.region)})<br/>Cả nước: ${fmt(r.national)}${unit} (G = ${g(r.national)})`
      },
    },
    xAxis: { type: 'value', min: Math.floor(lo - 2), max: Math.ceil(hi + 2), name: `Giá trị (${unit})`, nameLocation: 'middle', nameGap: 30 },
    yAxis: { type: 'category', inverse: true, data: rows.map((r) => r.name), axisLabel: { interval: 0, width: 200, overflow: 'truncate' } },
    series: [
      { name: 'ẩn', type: 'bar', stack: 'range', silent: true, barWidth: 2, itemStyle: { color: 'transparent' }, data: rows.map((r) => Math.min(r.local, r.region ?? r.local, r.national ?? r.local)), tooltip: { show: false } },
      {
        name: 'nối',
        type: 'bar',
        stack: 'range',
        silent: true,
        barWidth: 2,
        itemStyle: { color: '#bfbfbf' },
        data: rows.map((r) => Math.max(r.local, r.region ?? r.local, r.national ?? r.local) - Math.min(r.local, r.region ?? r.local, r.national ?? r.local)),
        tooltip: { show: false },
      },
      dot('Bình quân cả nước', GOLD, 'diamond', 'national'),
      dot('Bình quân ĐBSCL', GREEN, 'triangle', 'region'),
      dot('Tỉnh', NAVY, 'circle', 'local'),
    ],
  }
}

/** Khoảng cách G (điểm %) với ĐBSCL và cả nước; vùng tô là ngưỡng tương đương ±0,5 điểm %. */
export function gapOption(rows: BenchmarkRow[], threshold = 0.5): EChartOption {
  const gap = (r: BenchmarkRow, ref?: number) => (ref == null ? null : (r.local - ref) * (r.inverse ? -1 : 1))
  const colorOf = (g: number | null) => (g == null ? SEMANTIC.none : Math.abs(g) <= threshold ? SEMANTIC.equivalent : g > 0 ? SEMANTIC.met : SEMANTIC.unmet)
  const bar = (name: string, key: 'region' | 'national', opacity: number) => ({
    name,
    type: 'bar',
    barMaxWidth: 12,
    itemStyle: { color: NAVY, opacity },
    data: rows.map((r) => {
      const g = gap(r, r[key])
      return { value: g, itemStyle: { color: colorOf(g), opacity }, label: { position: (g ?? 0) >= 0 ? 'right' : 'left' } }
    }),
    label: { show: true, fontSize: 11, formatter: (p: { value: number | null }) => (p.value == null ? '' : signed(p.value)) },
    labelLayout: { hideOverlap: true },
  })
  return {
    grid: { ...GRID, right: 56 },
    legend: { data: ['G so với ĐBSCL', 'G so với cả nước'] },
    tooltip: { trigger: 'axis', axisPointer: { type: 'shadow' }, valueFormatter: (v: number) => `${signed(v)} điểm %` },
    xAxis: { type: 'value', name: `Khoảng cách G (điểm %, dương là tốt hơn; vùng tô: tương đương ±${fmt(threshold, 1)})`, nameLocation: 'middle', nameGap: 30 },
    yAxis: { type: 'category', inverse: true, data: rows.map((r) => r.name), axisLabel: { interval: 0, width: 200, overflow: 'truncate' } },
    series: [
      {
        ...bar('G so với ĐBSCL', 'region', 1),
        markArea: {
          silent: true,
          itemStyle: { color: 'rgba(191, 144, 0, 0.12)' },
          label: { show: false },
          data: [[{ xAxis: -threshold }, { xAxis: threshold }]],
        },
        markLine: markLines([{ ...refLine('x', 0, '0', SEMANTIC.text, true), label: { show: false } }]),
      },
      bar('G so với cả nước', 'national', 0.55),
    ],
  }
}

/**
 * Biểu đồ thác nước: tỷ lệ chung năm trước, đóng góp từng đơn vị, tỷ lệ chung năm sau.
 * Nhiều hơn `maxUnits` đơn vị thì giữ các đơn vị đóng góp lớn nhất mỗi chiều, gộp phần còn lại.
 */
export function waterfallOption(c: ContributionResult, labels: { before: string; after: string }, maxUnits = 12): EChartOption {
  let units = c.units
  if (units.length > maxUnits) {
    const half = Math.floor(maxUnits / 2)
    const sorted = [...units].sort((a, b) => b.contribution - a.contribution)
    const keep = new Set([...sorted.slice(0, half), ...sorted.slice(-half)])
    const rest = units.filter((u) => !keep.has(u))
    units = [...sorted.slice(0, half), { label: `Các đơn vị khác (${rest.length})`, before: 0, after: 0, contribution: rest.reduce((s, u) => s + u.contribution, 0) }, ...sorted.slice(-half)]
  }
  const cats = [labels.before, ...units.map((u) => u.label), labels.after]
  const base: (number | string)[] = []
  const up: (number | string)[] = []
  const down: (number | string)[] = []
  const total: (number | string)[] = []
  let cum = c.before
  const push = (b: number, u: number | string, d: number | string, t: number | string) => {
    base.push(b)
    up.push(u)
    down.push(d)
    total.push(t)
  }
  push(0, '-', '-', c.before)
  for (const u of units) {
    if (u.contribution >= 0) push(cum, u.contribution, '-', '-')
    else push(cum + u.contribution, '-', -u.contribution, '-')
    cum += u.contribution
  }
  push(0, '-', '-', c.after)
  // Biên trục theo mọi mức tích lũy, để không cột nào bị cắt.
  const levels = [c.before, c.after]
  let run = c.before
  for (const u of units) {
    run += u.contribution
    levels.push(run)
  }
  const lo = Math.min(...levels)
  const hi = Math.max(...levels)
  const pad = Math.max(0.1, (hi - lo) * 0.2)
  return {
    grid: { ...GRID, bottom: 72 },
    legend: { data: ['Tỷ lệ chung', 'Kéo lên', 'Kéo xuống'] },
    tooltip: {
      trigger: 'axis',
      axisPointer: { type: 'shadow' },
      formatter: (ps: { dataIndex: number }[]) => {
        const i = ps[0]?.dataIndex ?? 0
        if (i === 0) return `${labels.before}: ${fmt(c.before)}%`
        if (i === cats.length - 1) return `${labels.after}: ${fmt(c.after)}% (${signed(c.change)} điểm %)`
        const u = units[i - 1]
        return u ? `<b>${u.label}</b><br/>Đóng góp: ${signed(u.contribution, 3)} điểm %` : ''
      },
    },
    xAxis: { type: 'category', data: cats, axisLabel: { interval: 0, rotate: 35, width: 150, overflow: 'truncate' } },
    yAxis: { type: 'value', min: Math.floor((lo - pad) * 10) / 10, max: Math.ceil((hi + pad) * 10) / 10, name: 'Tỷ lệ (%)', nameTextStyle: { align: 'left' } },
    series: [
      { name: 'ẩn', type: 'bar', stack: 'w', silent: true, itemStyle: { color: 'transparent' }, data: base, tooltip: { show: false } },
      { name: 'Tỷ lệ chung', type: 'bar', stack: 'w', itemStyle: { color: NAVY }, data: total, label: { show: true, position: 'top', formatter: (p: { value: number }) => `${fmt(p.value)}%`, fontSize: 12 } },
      { name: 'Kéo lên', type: 'bar', stack: 'w', itemStyle: { color: SEMANTIC.met }, data: up, label: { show: true, position: 'top', formatter: (p: { value: number }) => `+${fmt(p.value, 2)}`, fontSize: 11 } },
      { name: 'Kéo xuống', type: 'bar', stack: 'w', itemStyle: { color: SEMANTIC.unmet }, data: down, label: { show: true, position: 'bottom', formatter: (p: { value: number }) => `−${fmt(p.value, 2)}`, fontSize: 11 } },
    ],
  }
}

// ---------------------------------------------------------------------------------------------
// Toàn cảnh: cột chồng, radar, bảng nhiệt trạng thái, đồng hồ tiến độ
// ---------------------------------------------------------------------------------------------

/** Cột chồng 100% (ví dụ tỷ lệ xếp loại theo cấp học); nhãn chỉ hiện khi phần đủ lớn để không đè. */
export function stackedBarOption(categories: string[], series: { name: string; values: number[] }[], unit = '%'): EChartOption {
  return {
    grid: GRID,
    legend: { data: series.map((s) => s.name) },
    tooltip: { trigger: 'axis', axisPointer: { type: 'shadow' }, valueFormatter: (v: number) => `${fmt(v, 1)}${unit}` },
    xAxis: { type: 'category', data: categories, axisLabel: { interval: 0 } },
    yAxis: { type: 'value', max: unit === '%' ? 100 : undefined, name: unit === '%' ? 'Tỷ lệ (%)' : unit, nameTextStyle: { align: 'left' } },
    series: series.map((s, i) => ({
      name: s.name,
      type: 'bar',
      stack: 'total',
      barMaxWidth: 56,
      itemStyle: { color: OFFICIAL_COLORS[i % OFFICIAL_COLORS.length], borderColor: '#fff', borderWidth: 0.5 },
      data: s.values,
      label: { show: true, color: '#fff', fontSize: 12, formatter: (p: { value: number }) => (p.value >= 6 ? fmt(p.value, 1) : '') },
    })),
  }
}

/** Radar so sánh tỷ lệ chỉ số đạt theo nhóm giữa tỉnh, ĐBSCL và cả nước. */
export function radarOption(axes: string[], series: { name: string; values: number[] }[], max = 100): EChartOption {
  return {
    legend: { data: series.map((s) => s.name) },
    tooltip: { trigger: 'item' },
    radar: {
      center: ['50%', '54%'],
      radius: '62%',
      indicator: axes.map((name) => ({ name, max })),
      axisName: { color: SEMANTIC.text, fontSize: 13 },
      splitLine: { lineStyle: { color: '#d9d9d9' } },
      splitArea: { show: false },
    },
    series: [
      {
        type: 'radar',
        data: series.map((s, i) => ({
          name: s.name,
          value: s.values,
          symbolSize: 5,
          lineStyle: { width: i === 0 ? 2.5 : 1.5, type: i === 0 ? 'solid' : 'dashed', color: OFFICIAL_COLORS[i] },
          itemStyle: { color: OFFICIAL_COLORS[i] },
          areaStyle: i === 0 ? { color: SEMANTIC.band } : undefined,
        })),
      },
    ],
  }
}

export type CellStatus = 'met' | 'equivalent' | 'unmet' | 'none'
const STATUS_INDEX: Record<CellStatus, number> = { met: 0, equivalent: 1, unmet: 2, none: 3 }

/** Bảng nhiệt trạng thái: mỗi ô là một chỉ số, mỗi hàng là một nhóm. */
export function statusHeatmapOption(groups: { code: string; name: string }[], cells: { code: string; group: string; status: CellStatus; label?: string }[]): EChartOption {
  const maxCols = Math.max(...groups.map((g) => cells.filter((c) => c.group === g.code).length), 1)
  const data = groups.flatMap((g, gi) =>
    cells.filter((c) => c.group === g.code).map((c, ci) => ({ value: [ci, gi, STATUS_INDEX[c.status]], name: c.code, label2: c.label })),
  )
  return {
    grid: { ...GRID, bottom: 72 },
    tooltip: { trigger: 'item', formatter: (p: { data: { name: string; label2?: string } }) => `<b>${p.data.name}</b>${p.data.label2 ? `<br/>${p.data.label2}` : ''}` },
    xAxis: { type: 'category', data: Array.from({ length: maxCols }, (_, i) => String(i + 1)), show: false },
    yAxis: { type: 'category', inverse: true, data: groups.map((g) => `${g.code}. ${g.name}`), axisLabel: { interval: 0, width: 280, overflow: 'truncate' }, axisTick: { show: false }, axisLine: { show: false } },
    visualMap: {
      type: 'piecewise',
      orient: 'horizontal',
      left: 'center',
      bottom: 0,
      dimension: 2,
      pieces: [
        { value: 0, label: 'Đạt', color: SEMANTIC.met },
        { value: 1, label: 'Tương đương', color: SEMANTIC.equivalent },
        { value: 2, label: 'Chưa đạt', color: SEMANTIC.unmet },
        { value: 3, label: 'Chưa có số liệu', color: SEMANTIC.none },
      ],
      textStyle: { fontSize: 13 },
    },
    series: [
      {
        type: 'heatmap',
        data,
        label: { show: true, color: '#fff', fontSize: 12, fontWeight: 'bold', formatter: (p: { name: string }) => p.name },
        itemStyle: { borderColor: '#fff', borderWidth: 3 },
      },
    ],
  }
}

/** Đồng hồ tiến độ: tỷ lệ chỉ số đạt chỉ tiêu năm trên số chỉ số có chỉ tiêu. */
export function progressGaugeOption(met: number, judged: number): EChartOption {
  const pct = judged > 0 ? (met / judged) * 100 : 0
  return {
    series: [
      {
        type: 'gauge',
        startAngle: 180,
        endAngle: 0,
        min: 0,
        max: 100,
        radius: '90%',
        center: ['50%', '72%'],
        progress: { show: true, width: 18, itemStyle: { color: pct >= 70 ? SEMANTIC.met : pct >= 50 ? SEMANTIC.equivalent : SEMANTIC.unmet } },
        axisLine: { lineStyle: { width: 18, color: [[1, '#e7e6e6']] } },
        axisTick: { show: false },
        splitLine: { length: 8, lineStyle: { color: '#7f7f7f', width: 1 } },
        axisLabel: { distance: 26, fontSize: 12, color: '#595959' },
        pointer: { show: false },
        anchor: { show: false },
        title: { offsetCenter: [0, '18%'], fontSize: 14, color: SEMANTIC.text },
        detail: { offsetCenter: [0, '-22%'], fontSize: 30, fontWeight: 'bold', color: SEMANTIC.text, formatter: () => `${fmt(pct, 1)}%` },
        data: [{ value: pct, name: `${met}/${judged} chỉ số đạt chỉ tiêu năm` }],
      },
    ],
  }
}

