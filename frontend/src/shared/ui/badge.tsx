import { cva, type VariantProps } from 'class-variance-authority'
import type { ComponentProps } from 'react'
import { cn } from '@/shared/lib/cn'

// Theo shadcn/ui, thêm các biến thể trạng thái chỉ số.
const badgeVariants = cva('inline-flex w-fit shrink-0 items-center justify-center gap-1 whitespace-nowrap rounded-md border px-2 py-0.5 text-xs font-medium', {
  variants: {
    variant: {
      default: 'border-transparent bg-primary text-primary-foreground',
      secondary: 'border-transparent bg-secondary text-secondary-foreground',
      outline: 'text-foreground',
      met: 'border-transparent bg-status-met/15 text-status-met',
      equivalent: 'border-transparent bg-status-equivalent/20 text-foreground',
      unmet: 'border-transparent bg-status-unmet/15 text-status-unmet',
      none: 'border-transparent bg-muted text-muted-foreground',
    },
  },
  defaultVariants: { variant: 'secondary' },
})

export function Badge({ className, variant, ...props }: ComponentProps<'span'> & VariantProps<typeof badgeVariants>) {
  return <span data-slot="badge" className={cn(badgeVariants({ variant }), className)} {...props} />
}
