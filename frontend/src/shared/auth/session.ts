/**
 * Phiên người dùng và phân quyền phía giao diện.
 *
 * Giao diện chỉ ẩn/hiện theo quyền cho dễ dùng; quyền thật được backend và
 * PostgreSQL Row-Level Security kiểm tra (docs/security.md, mục 4).
 */
export type Role =
  | 'system_admin'
  | 'department_leader' // Lãnh đạo Sở
  | 'department_staff' // Chuyên viên phòng thuộc Sở
  | 'commune_officer' // Cán bộ cấp xã
  | 'school_principal' // Hiệu trưởng
  | 'school_data_entry' // Người nhập liệu tại trường
  | 'viewer' // Người xem

export type UnitLevel = 'province' | 'commune' | 'school'

export interface Session {
  userName: string
  role: Role
  unit: { id: string; name: string; level: UnitLevel }
  /** Phòng chủ trì (với chuyên viên Sở), ví dụ GDPT, KHTC. */
  leadUnit?: string
}

export type Permission =
  | 'dashboard:view'
  | 'map:view'
  | 'data:enter'
  | 'data:approve'
  | 'data:lock'
  | 'report:view'
  | 'report:export'
  | 'admin:manage'

const MATRIX: Record<Role, readonly Permission[]> = {
  system_admin: ['dashboard:view', 'admin:manage'],
  department_leader: ['dashboard:view', 'map:view', 'data:approve', 'data:lock', 'report:view', 'report:export'],
  department_staff: ['dashboard:view', 'map:view', 'data:enter', 'data:approve', 'report:view', 'report:export'],
  commune_officer: ['dashboard:view', 'map:view', 'data:enter', 'data:approve', 'report:view', 'report:export'],
  school_principal: ['dashboard:view', 'data:approve', 'report:view', 'report:export'],
  school_data_entry: ['dashboard:view', 'data:enter', 'report:view'],
  viewer: ['dashboard:view', 'map:view', 'report:view'],
}

export function can(session: Session | null, permission: Permission): boolean {
  return !!session && MATRIX[session.role].includes(permission)
}

/**
 * Phiên tạm khi chưa có đăng nhập (đến v0.4.0): chuyên viên Sở, phạm vi toàn tỉnh.
 */
export const DEV_SESSION: Session = {
  userName: 'Chuyên viên (demo)',
  role: 'department_staff',
  unit: { id: 'province', name: 'Sở GDĐT', level: 'province' },
  leadUnit: 'GDPT',
}
