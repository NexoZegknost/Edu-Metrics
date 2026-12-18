import { describe, expect, it } from 'vitest'
import { breakdownLabel, hasTarget, targetYears, type Indicator } from './model'

const base = {
  code: 'A2',
  group: 'A',
  name: 'x',
  formula: 'x',
  direction: 'inverse',
  unit: 'percent',
  comparability: 2,
  supplementary: false,
  components: [],
  baseline: { text: 'x' },
  lead_units: ['GDPT'],
} satisfies Partial<Indicator>

describe('indicator model', () => {
  it('reads targets by year', () => {
    const ind = {
      ...base,
      targets: { '2028': { text: 'b' }, '2027': { text: 'a', values: { main: { TH: 0.04 } } } },
    } as Indicator
    expect(targetYears(ind)).toEqual([2027, 2028])
    expect(hasTarget(ind)).toBe(true)
    expect(hasTarget(ind, 2028)).toBe(false)
    expect(hasTarget(ind, 2030)).toBe(false)
  })

  it('labels breakdown codes', () => {
    expect(breakdownLabel('TOTAL')).toBe('Chung')
    expect(breakdownLabel('L1', { breakdowns: { L1: 'Lớp 1' } })).toBe('Lớp 1')
    expect(breakdownLabel('XX')).toBe('XX')
  })
})
