import type { ComponentProps } from 'react'
import { cn } from '../../lib/utils'

export function Input({ className, ...props }: ComponentProps<'input'>) {
  return (
    <input
      className={cn(
        'h-11 w-full rounded-lg border border-line bg-canvas/70 px-3.5 text-[15px] text-ink shadow-[inset_0_1px_0_rgba(255,255,255,0.02)] transition placeholder:text-muted/50',
        'focus:border-accent/60 focus:outline-none focus:ring-4 focus:ring-accent/10',
        'aria-invalid:border-danger/50 aria-invalid:focus:border-danger/70 aria-invalid:focus:ring-danger/10',
        'disabled:cursor-not-allowed disabled:opacity-60',
        className,
      )}
      {...props}
    />
  )
}
