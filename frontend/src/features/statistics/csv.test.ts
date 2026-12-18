import { describe, expect, it } from 'vitest'
import { formatCounts, parseCounts } from './csv'
import { sampleCommuneCounts } from './sampleData'

describe('parseCounts', () => {
  it('đọc CSV có tiêu đề và dữ liệu dán từ Excel', () => {
    const r = parseCounts('Đơn vị,Tử số,Mẫu số\nXã A,90,100\n\nXã B\t1.234,5\t2.000')
    expect(r.errors).toEqual([])
    expect(r.units).toEqual([
      { label: 'Xã A', numerator: 90, denominator: 100 },
      { label: 'Xã B', numerator: 1234.5, denominator: 2000 },
    ])
  })
  it('báo lỗi dòng sai', () => {
    const r = parseCounts('A,5,2\nB,x,3\nC,1\nA2,1,2\nA2,1,2')
    expect(r.units).toHaveLength(1)
    expect(r.errors).toHaveLength(4)
  })
  it('đọc lại đúng dữ liệu đã định dạng', () => {
    const { before } = sampleCommuneCounts()
    expect(parseCounts(formatCounts(before)).units).toEqual(before)
  })
})
