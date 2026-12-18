import { describe, expect, it } from 'vitest'
import { DEV_SESSION, can, type Session } from './session'

const school: Session = { userName: 't', role: 'school_data_entry', unit: { id: 's1', name: 'THCS A', level: 'school' } }

describe('can', () => {
  it('denies everything without a session', () => {
    expect(can(null, 'dashboard:view')).toBe(false)
  })
  it('lets school data entry enter but not approve or lock', () => {
    expect(can(school, 'data:enter')).toBe(true)
    expect(can(school, 'data:approve')).toBe(false)
    expect(can(school, 'data:lock')).toBe(false)
  })
  it('keeps admin out of data workflow', () => {
    const admin: Session = { ...DEV_SESSION, role: 'system_admin' }
    expect(can(admin, 'admin:manage')).toBe(true)
    expect(can(admin, 'data:enter')).toBe(false)
  })
})
