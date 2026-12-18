import { describe, expect, it } from 'vitest'
import { formatNumber, formatPP, formatPercent } from './format'

describe('format vi-VN', () => {
  it('formats percents with comma decimals', () => {
    expect(formatPercent(98.84)).toBe('98,84%')
    expect(formatPercent(12.5)).toBe('12,5%')
    expect(formatPercent(null)).toBe('—')
  })
  it('formats thousands with dots', () => {
    expect(formatNumber(48454)).toBe('48.454')
  })
  it('formats percentage points with sign', () => {
    expect(formatPP(0.07)).toBe('+0,07 điểm %')
    expect(formatPP(-0.5)).toBe('−0,5 điểm %')
  })
})
