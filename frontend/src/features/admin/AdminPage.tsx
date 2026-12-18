import { PageHeader } from '@/shared/ui/page-header'
import { Planned } from '@/shared/ui/state'

export function AdminPage() {
  return (
    <>
      <PageHeader title="Quản trị" />
      <Planned version="v0.4.0">
        Quản lý người dùng, vai trò và phạm vi đơn vị (Sở → xã → trường); danh mục đơn vị; danh mục chỉ số; nhật ký thao tác.
      </Planned>
    </>
  )
}
