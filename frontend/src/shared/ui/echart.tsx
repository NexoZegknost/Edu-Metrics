import { Download } from 'lucide-react'
import { useEffect, useMemo, useRef } from 'react'
import { cn } from '@/shared/lib/cn'
import { Button } from './button'
import { exportPNG, exportSVG } from './chart-export'
import { echarts, OFFICIAL_THEME, type EChartOption } from './echart-core'

interface EChartProps {
  option: EChartOption
  className?: string
  /**
   * Tiêu đề in trên biểu đồ và dùng làm tên tệp khi xuất. Có tiêu đề thì hiện nút xuất PNG/SVG
   * và biểu đồ dùng phong cách văn bản hành chính (Times New Roman).
   */
  title?: string
  /** Dòng phụ dưới tiêu đề, ví dụ nguồn số liệu, năm học. */
  subtitle?: string
}

/** Bọc ECharts cho React: tự khởi tạo, cập nhật option, đổi kích thước và hủy. */
export function EChart({ option, className, title, subtitle }: EChartProps) {
  const ref = useRef<HTMLDivElement>(null)
  const chart = useRef<echarts.ECharts | null>(null)
  const official = title !== undefined

  const full = useMemo<EChartOption>(
    () => (title ? { ...option, title: { text: title, subtext: subtitle, top: 0 } } : option),
    [option, title, subtitle],
  )

  useEffect(() => {
    if (!ref.current) return
    const instance = echarts.init(ref.current, official ? OFFICIAL_THEME : undefined)
    chart.current = instance
    const observer = new ResizeObserver(() => instance.resize())
    observer.observe(ref.current)
    return () => {
      observer.disconnect()
      instance.dispose()
      chart.current = null
    }
  }, [official])

  useEffect(() => {
    chart.current?.setOption(full, { notMerge: true })
  }, [full])

  if (!title) return <div ref={ref} className={cn('h-72 w-full', className)} />

  return (
    <figure className="grid gap-2">
      <div ref={ref} role="img" aria-label={title} className={cn('h-96 w-full', className)} />
      <figcaption className="flex justify-end gap-2">
        <Button variant="outline" size="sm" onClick={() => exportPNG(full, title)} title="Ảnh PNG 1600×900, độ phân giải gấp đôi">
          <Download /> PNG
        </Button>
        <Button variant="outline" size="sm" onClick={() => exportSVG(full, title)} title="Ảnh vector SVG, phóng to không vỡ nét">
          <Download /> SVG
        </Button>
      </figcaption>
    </figure>
  )
}
