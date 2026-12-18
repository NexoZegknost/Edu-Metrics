import { useEffect, useRef } from 'react'
import { cn } from '@/shared/lib/cn'
import { echarts, type EChartOption } from './echart-core'

/** Bọc ECharts cho React: tự khởi tạo, cập nhật option, đổi kích thước và hủy. */
export function EChart({ option, className }: { option: EChartOption; className?: string }) {
  const ref = useRef<HTMLDivElement>(null)
  const chart = useRef<echarts.ECharts | null>(null)

  useEffect(() => {
    if (!ref.current) return
    const instance = echarts.init(ref.current)
    chart.current = instance
    const observer = new ResizeObserver(() => instance.resize())
    observer.observe(ref.current)
    return () => {
      observer.disconnect()
      instance.dispose()
      chart.current = null
    }
  }, [])

  useEffect(() => {
    chart.current?.setOption(option, { notMerge: true })
  }, [option])

  return <div ref={ref} className={cn('h-72 w-full', className)} />
}
