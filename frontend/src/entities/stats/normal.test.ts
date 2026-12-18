import { describe, expect, it } from 'vitest'
import { formatP, probabilityLabel } from './interpret'
import { normalQuantile, qqPoints } from './normal'

describe('normalQuantile', () => {
  it('khớp giá trị tra bảng', () => {
    expect(normalQuantile(0.975)).toBeCloseTo(1.959964, 6)
    expect(normalQuantile(0.5)).toBe(0)
    expect(normalQuantile(0.001)).toBeCloseTo(-3.090232, 5)
  })
  it('qqPoints sắp xếp tăng và đối xứng', () => {
    const pts = qqPoints([3, 1, 2])
    expect(pts.map((p) => p[1])).toEqual([1, 2, 3])
    expect(pts[0]![0]).toBeCloseTo(-pts[2]![0], 12)
  })
})

describe('diễn giải', () => {
  it('formatP', () => {
    expect(formatP(0.0001)).toBe('< 0,001')
    expect(formatP(0.0123)).toBe('0,012')
  })
  it('probabilityLabel', () => {
    expect(probabilityLabel(0.95)).toBe('gần như chắc chắn đạt')
    expect(probabilityLabel(0.5)).toBe('khó đoán')
  })
})
