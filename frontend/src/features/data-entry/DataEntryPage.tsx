import { zodResolver } from '@hookform/resolvers/zod'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useForm, useWatch } from 'react-hook-form'
import { indicatorQueries } from '@/entities/indicator'
import { formatPercent } from '@/shared/lib/format'
import { Button } from '@/shared/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/shared/ui/card'
import { FieldError, Input, Label, NativeSelect } from '@/shared/ui/form'
import { PageHeader } from '@/shared/ui/page-header'
import { Planned } from '@/shared/ui/state'
import { observationSchema, rateOf, type Observation, type ObservationInput } from './observationSchema'

export function DataEntryPage() {
  const { data: indicators } = useSuspenseQuery(indicatorQueries.list())
  const [saved, setSaved] = useState<Observation | null>(null)
  const form = useForm<ObservationInput, unknown, Observation>({
    resolver: zodResolver(observationSchema),
    defaultValues: { indicatorCode: 'A2', educationLevel: 'THPT', numerator: '', denominator: '', source: '' },
    mode: 'onChange',
  })
  const { errors } = form.formState
  const [num, den] = useWatch({ control: form.control, name: ['numerator', 'denominator'] })
  const preview = Number(den) > 0 && num !== '' ? rateOf({ numerator: Number(num), denominator: Number(den) }) : null

  return (
    <>
      <PageHeader title="Nhập liệu" description="Nhập tử số và mẫu số theo đơn vị; tỷ lệ được tính và kiểm tra ngay khi nhập." />
      <div className="grid gap-4 lg:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle>Nhập theo biểu mẫu</CardTitle>
            <CardDescription>Số liệu năm học được chọn ở thanh lọc phía trên.</CardDescription>
          </CardHeader>
          <CardContent>
            <form className="grid gap-4" onSubmit={form.handleSubmit((v) => setSaved(v))} noValidate>
              <Label>
                Chỉ số
                <NativeSelect {...form.register('indicatorCode')}>
                  {indicators.map((i) => (
                    <option key={i.code} value={i.code}>{i.code}. {i.name}</option>
                  ))}
                </NativeSelect>
              </Label>
              <Label>
                Cấp học
                <NativeSelect {...form.register('educationLevel')}>
                  {['TH', 'THCS', 'THPT', 'GDTX', 'all'].map((l) => (
                    <option key={l} value={l}>{l === 'all' ? 'Chung' : l}</option>
                  ))}
                </NativeSelect>
              </Label>
              <div className="grid grid-cols-2 gap-4">
                <Label>
                  Tử số
                  <Input type="number" inputMode="decimal" min={0} step="any" aria-invalid={!!errors.numerator} {...form.register('numerator')} />
                  <FieldError>{errors.numerator?.message}</FieldError>
                </Label>
                <Label>
                  Mẫu số
                  <Input type="number" inputMode="decimal" min={0} step="any" aria-invalid={!!errors.denominator} {...form.register('denominator', { deps: ['numerator'] })} />
                  <FieldError>{errors.denominator?.message}</FieldError>
                </Label>
              </div>
              <Label>
                Nguồn số liệu
                <Input placeholder="VD: Báo cáo tổng kết năm học" aria-invalid={!!errors.source} {...form.register('source')} />
                <FieldError>{errors.source?.message}</FieldError>
              </Label>
              <div className="flex items-center justify-between">
                <p className="text-sm text-muted-foreground">
                  Tỷ lệ: <span className="font-medium text-foreground tabular-nums">{formatPercent(preview)}</span>
                </p>
                <Button type="submit">Lưu nháp</Button>
              </div>
              {saved ? (
                <p className="text-sm text-muted-foreground">
                  Hợp lệ: {saved.indicatorCode} = {formatPercent(rateOf(saved))}. Lưu lên máy chủ và gửi duyệt có ở v0.5.0.
                </p>
              ) : null}
            </form>
          </CardContent>
        </Card>
        <div className="self-start">
        <Planned version="v0.5.0">
          Tải tệp Excel theo mẫu biểu, kiểm tra từng dòng bằng cùng quy tắc với biểu mẫu. Luồng Nháp → Đã nộp → Đã duyệt → Đã chốt,
          người nhập và người duyệt là hai người khác nhau.
        </Planned>
        </div>
      </div>
    </>
  )
}
