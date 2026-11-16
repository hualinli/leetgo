import type { ComponentProps } from 'react'
import { cn } from '../../lib/utils'

export function Card({ className, ...props }: ComponentProps<'div'>) {
  return (
    <div
      className={cn(
        'rounded-2xl border border-line bg-panel/80 shadow-[0_30px_80px_-60px_rgba(0,0,0,1)] backdrop-blur-sm',
        className,
      )}
      {...props}
    />
  )
}
