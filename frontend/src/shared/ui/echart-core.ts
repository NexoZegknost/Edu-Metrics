import { BarChart, BoxplotChart, GaugeChart, HeatmapChart, LineChart, MapChart, RadarChart, ScatterChart } from 'echarts/charts'
import {
  GridComponent,
  LegendComponent,
  MarkAreaComponent,
  MarkLineComponent,
  RadarComponent,
  TitleComponent,
  TooltipComponent,
  VisualMapComponent,
} from 'echarts/components'
import * as echarts from 'echarts/core'
import { LabelLayout } from 'echarts/features'
import { CanvasRenderer, SVGRenderer } from 'echarts/renderers'

// Chỉ nạp phần ECharts cần dùng để giảm dung lượng. Cần loại biểu đồ mới thì đăng ký thêm ở đây.
echarts.use([
  BarChart,
  BoxplotChart,
  GaugeChart,
  HeatmapChart,
  LineChart,
  MapChart,
  RadarChart,
  ScatterChart,
  GridComponent,
  LegendComponent,
  MarkAreaComponent,
  MarkLineComponent,
  RadarComponent,
  TitleComponent,
  TooltipComponent,
  VisualMapComponent,
  LabelLayout,
  CanvasRenderer,
  SVGRenderer,
])

export type EChartOption = echarts.EChartsCoreOption

/** Màu biểu đồ khớp bảng màu chart của shadcn/ui (ECharts vẽ canvas nên cần mã màu cụ thể). */
export const CHART_COLORS = ['#e76e50', '#2a9d90', '#274754', '#e8c468', '#f4a462'] as const

/**
 * Phong cách văn bản hành chính: chữ Times New Roman, màu trầm hài hòa, dễ in đen trắng.
 * Màu theo thứ tự: xanh than, cam đất, xanh lá rêu, vàng đồng, tím than, xanh dương nhạt, nâu.
 */
export const OFFICIAL_FONT = "'Times New Roman', Times, 'Liberation Serif', serif"
export const OFFICIAL_COLORS = ['#1f4e79', '#c55a11', '#548235', '#bf9000', '#5b3f86', '#2e75b6', '#8c564b'] as const

/** Màu ngữ nghĩa dùng thống nhất: đạt / tương đương / chưa đạt / chưa có số liệu, đường tham chiếu. */
export const SEMANTIC = {
  met: '#548235',
  equivalent: '#bf9000',
  unmet: '#c00000',
  none: '#a6a6a6',
  reference: '#7f7f7f',
  target: '#c00000',
  band: 'rgba(31, 78, 121, 0.12)',
  bandStrong: 'rgba(31, 78, 121, 0.25)',
  text: '#1f1f1f',
} as const

export const OFFICIAL_THEME = 'edumetrics-official'

const axis = {
  axisLine: { show: true, lineStyle: { color: '#595959' } },
  axisTick: { show: true, lineStyle: { color: '#595959' } },
  axisLabel: { color: SEMANTIC.text, fontSize: 13, hideOverlap: true },
  nameTextStyle: { color: SEMANTIC.text, fontSize: 13, fontStyle: 'italic' },
  splitLine: { show: true, lineStyle: { color: '#d9d9d9', type: 'dashed' } },
}

echarts.registerTheme(OFFICIAL_THEME, {
  color: [...OFFICIAL_COLORS],
  backgroundColor: '#ffffff',
  textStyle: { fontFamily: OFFICIAL_FONT, color: SEMANTIC.text, fontSize: 13 },
  title: {
    left: 'center',
    textStyle: { fontFamily: OFFICIAL_FONT, fontSize: 16, fontWeight: 'bold', color: SEMANTIC.text },
    subtextStyle: { fontFamily: OFFICIAL_FONT, fontSize: 13, fontStyle: 'italic', color: '#404040' },
  },
  legend: {
    bottom: 4,
    left: 'center',
    itemGap: 16,
    itemWidth: 22,
    textStyle: { fontFamily: OFFICIAL_FONT, fontSize: 13, color: SEMANTIC.text },
  },
  tooltip: {
    textStyle: { fontFamily: OFFICIAL_FONT, fontSize: 13 },
    confine: true,
  },
  categoryAxis: { ...axis, splitLine: { show: false } },
  valueAxis: axis,
  logAxis: axis,
  markLine: { label: { fontFamily: OFFICIAL_FONT } },
})

export { echarts }
