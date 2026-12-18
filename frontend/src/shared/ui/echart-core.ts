import { BarChart, LineChart, MapChart } from 'echarts/charts'
import { GridComponent, LegendComponent, TooltipComponent, VisualMapComponent } from 'echarts/components'
import * as echarts from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'

// Chỉ nạp phần ECharts cần dùng để giảm dung lượng. Cần loại biểu đồ mới thì đăng ký thêm ở đây.
echarts.use([BarChart, LineChart, MapChart, GridComponent, LegendComponent, TooltipComponent, VisualMapComponent, CanvasRenderer])

export type EChartOption = echarts.EChartsCoreOption

/** Màu biểu đồ khớp bảng màu chart của shadcn/ui (ECharts vẽ canvas nên cần mã màu cụ thể). */
export const CHART_COLORS = ['#e76e50', '#2a9d90', '#274754', '#e8c468', '#f4a462'] as const

export { echarts }
