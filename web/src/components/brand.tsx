import { Code2 } from 'lucide-react'
import { cn } from '../lib/utils'

type BrandProps = {
  className?: string
}

export function Brand({ className }: BrandProps) {
  return (
    <span className={cn('inline-flex items-center gap-2.5', className)}>
      <span
        aria-hidden="true"
        className="grid size-8 place-items-center rounded-[10px] bg-accent text-accent-ink shadow-[0_0_26px_-8px_var(--color-accent)]"
      >
        <Code2 className="size-4.5" strokeWidth={2.4} />
      </span>
      <span className="font-mono text-[16px] font-semibold tracking-[-0.02em] text-ink">
        leetgo
        <span className="text-accent">_</span>
      </span>
      <span className="sr-only">LeetGo 在线判题</span>
    </span>
  )
}
