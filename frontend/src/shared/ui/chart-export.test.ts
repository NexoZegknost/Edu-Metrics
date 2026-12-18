import { describe, expect, it } from 'vitest'
import { fileSlug } from './chart-export'

describe('fileSlug', () => {
  it('bỏ dấu tiếng Việt và ký tự đặc biệt', () => {
    expect(fileSlug('Biểu đồ phễu: Tỷ lệ đạt chuẩn (Đợt 1)')).toBe('bieu-do-pheu-ty-le-dat-chuan-dot-1')
    expect(fileSlug('***')).toBe('bieu-do')
  })
})
