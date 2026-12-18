import { BarChart3, ClipboardEdit, FileText, LayoutDashboard, Map, Settings, Sigma } from 'lucide-react'
import type { LucideIcon } from 'lucide-react'
import type { Permission } from '@/shared/auth/session'

/**
 * Sổ đăng ký phân hệ: một nơi khai báo menu, đường dẫn và quyền cần có.
 *
 * Thêm một màn hình mới:
 *   1. tạo thư mục src/features/<ten-phan-he>/ chứa trang và component;
 *   2. tạo route mỏng src/routes/<duong-dan>.tsx gọi trang đó (dùng requirePermission);
 *   3. thêm một dòng vào AppModules bên dưới.
 */
export interface AppModule {
  id: string
  label: string
  to: '/' | '/chi-so' | '/thong-ke' | '/ban-do' | '/nhap-lieu' | '/bao-cao' | '/quan-tri'
  icon: LucideIcon
  permission: Permission
}

export const AppModules: readonly AppModule[] = [
  { id: 'overview', label: 'Tổng quan', to: '/', icon: LayoutDashboard, permission: 'dashboard:view' },
  { id: 'indicators', label: 'Chỉ số', to: '/chi-so', icon: BarChart3, permission: 'dashboard:view' },
  { id: 'statistics', label: 'Phân tích thống kê', to: '/thong-ke', icon: Sigma, permission: 'dashboard:view' },
  { id: 'map', label: 'Bản đồ', to: '/ban-do', icon: Map, permission: 'map:view' },
  { id: 'data-entry', label: 'Nhập liệu', to: '/nhap-lieu', icon: ClipboardEdit, permission: 'data:enter' },
  { id: 'reports', label: 'Báo cáo', to: '/bao-cao', icon: FileText, permission: 'report:view' },
  { id: 'admin', label: 'Quản trị', to: '/quan-tri', icon: Settings, permission: 'admin:manage' },
]
