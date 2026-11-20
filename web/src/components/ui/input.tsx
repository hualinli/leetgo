import type { ComponentProps } from 'react'
import { cn } from '../../lib/utils'

export function Input({ className, ...props }: ComponentProps<'input'>) {
  return (
    <input
      className={cn(
        'h-11 w-full rounded-lg border border-line-strong bg-panel px-3.5 text-[15px] text-ink transition placeholder:text-muted',
        'focus:border-accent focus:outline-none focus:ring-4 focus:ring-accent-soft',
        'aria-invalid:border-danger aria-invalid:focus:border-danger aria-invalid:focus:ring-danger-soft',
        'disabled:cursor-not-allowed disabled:opacity-60',
        className,
      )}
      {...props}
    />
  )
}
