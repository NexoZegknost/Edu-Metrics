import type { ComponentProps } from 'react'
import { cn } from '@/shared/lib/cn'

// Ô nhập, nhãn và ô chọn theo kiểu shadcn/ui (dùng thẻ HTML gốc cho đơn giản, dễ truy cập).
const field =
  'h-9 w-full min-w-0 rounded-md border border-input bg-transparent px-3 py-1 text-sm shadow-xs transition-[color,box-shadow] outline-none placeholder:text-muted-foreground focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50 disabled:opacity-50 aria-invalid:border-destructive aria-invalid:ring-destructive/20'

export function Input({ className, ...props }: ComponentProps<'input'>) {
  return <input data-slot="input" className={cn(field, className)} {...props} />
}

export function NativeSelect({ className, ...props }: ComponentProps<'select'>) {
  return <select data-slot="select" className={cn(field, 'pr-8', className)} {...props} />
}

export function Label({ className, ...props }: ComponentProps<'label'>) {
  return <label data-slot="label" className={cn('flex flex-col gap-2 text-sm font-medium leading-none', className)} {...props} />
}

export function FieldError({ children }: { children?: string }) {
  return children ? <p className="text-sm font-normal text-destructive">{children}</p> : null
}
