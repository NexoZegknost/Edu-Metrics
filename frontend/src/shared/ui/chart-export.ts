import { echarts, OFFICIAL_THEME, type EChartOption } from './echart-core'

/** Tải một tệp về máy từ data URL hoặc Blob. */
function download(name: string, href: string) {
  const a = document.createElement('a')
  a.href = href
  a.download = name
  document.body.appendChild(a)
  a.click()
  a.remove()
}

/** Tên tệp an toàn từ tiêu đề tiếng Việt: bỏ dấu, thay khoảng trắng bằng gạch nối. */
export function fileSlug(title: string): string {
  const s = title
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '')
    .replace(/đ/g, 'd')
    .replace(/Đ/g, 'D')
    .replace(/[^a-zA-Z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '')
    .toLowerCase()
  return s || 'bieu-do'
}

/** Kích thước xuất mặc định: tỷ lệ 16:9, đủ rộng để nhãn không đè nhau khi chèn vào văn bản A4. */
export const EXPORT_SIZE = { width: 1600, height: 900 } as const

/**
 * Vẽ lại biểu đồ ở kích thước cố định ngoài màn hình rồi xuất, để tệp xuất không phụ thuộc
 * kích thước cửa sổ. Tắt hiệu ứng để ảnh có ngay.
 */
function renderOffscreen(option: EChartOption, renderer: 'canvas' | 'svg') {
  const el = document.createElement('div')
  el.style.cssText = `position:fixed;left:-10000px;top:0;width:${EXPORT_SIZE.width}px;height:${EXPORT_SIZE.height}px`
  document.body.appendChild(el)
  const chart = echarts.init(el, OFFICIAL_THEME, { renderer, ...EXPORT_SIZE })
  chart.setOption({ ...option, animation: false })
  return {
    chart,
    dispose() {
      chart.dispose()
      el.remove()
    },
  }
}

export function exportPNG(option: EChartOption, title: string) {
  const r = renderOffscreen(option, 'canvas')
  try {
    download(`${fileSlug(title)}.png`, r.chart.getDataURL({ type: 'png', pixelRatio: 2, backgroundColor: '#ffffff' }))
  } finally {
    r.dispose()
  }
}

export function exportSVG(option: EChartOption, title: string) {
  const r = renderOffscreen(option, 'svg')
  try {
    const svg = (r.chart as unknown as { renderToSVGString(): string }).renderToSVGString()
    const url = URL.createObjectURL(new Blob([svg], { type: 'image/svg+xml;charset=utf-8' }))
    download(`${fileSlug(title)}.svg`, url)
    setTimeout(() => URL.revokeObjectURL(url), 1000)
  } finally {
    r.dispose()
  }
}
