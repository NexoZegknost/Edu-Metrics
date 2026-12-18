import { useGlobalFilters } from '@/shared/config/useGlobalFilters'
import { PageHeader } from '@/shared/ui/page-header'
import { Planned } from '@/shared/ui/state'

export function ReportsPage() {
  const { year, level } = useGlobalFilters()
  return (
    <>
      <PageHeader title="Báo cáo" description={`Kỳ báo cáo: năm học ${year}, cấp học: ${level === 'all' ? 'tất cả' : level}`} />
      <Planned version="v0.6.0">
        Chọn kỳ và cấp độ (toàn tỉnh / xã / trường), xem trước rồi xuất Excel hoặc PDF theo các phụ lục của bộ chỉ số:
        Phụ lục I (biểu theo dõi nhóm A-G), Phụ lục II (chỉ tiêu 2027-2030), Phụ lục III (biểu đánh giá hằng năm, bảng điều hành).
      </Planned>
    </>
  )
}
