import { describe, expect, it } from 'vitest'
import { observationSchema, rateOf } from './observationSchema'

const valid = { indicatorCode: 'A2', educationLevel: 'THPT', numerator: '157', denominator: '10000', source: 'Tổng kết năm học' }

describe('observationSchema', () => {
  it('accepts valid input and coerces numbers', () => {
    const r = observationSchema.parse(valid)
    expect(r.numerator).toBe(157)
    expect(rateOf(r)).toBeCloseTo(1.57)
  })
  it('rejects numerator greater than denominator', () => {
    const r = observationSchema.safeParse({ ...valid, numerator: '20000' })
    expect(r.success).toBe(false)
  })
  it('rejects zero denominator and unknown codes', () => {
    expect(observationSchema.safeParse({ ...valid, denominator: '0' }).success).toBe(false)
    expect(observationSchema.safeParse({ ...valid, indicatorCode: 'Z9' }).success).toBe(false)
  })
})

describe('observationSchema with missing denominator', () => {
  it('reports the denominator, not the numerator', () => {
    const r = observationSchema.safeParse({ ...valid, denominator: '' })
    expect(r.success).toBe(false)
    const paths = r.error?.issues.map((i) => i.path.join('.'))
    expect(paths).toContain('denominator')
    expect(paths).not.toContain('numerator')
  })
})
