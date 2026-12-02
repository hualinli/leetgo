import type { ReactNode } from 'react'
import { cn } from '../../lib/utils'

export function TabButton({
  id,
  panelId,
  selected,
  onClick,
  children,
}: {
  id: string
  panelId: string
  selected: boolean
  onClick: () => void
  children: ReactNode
}) {
  return (
    <button
      type="button"
      role="tab"
      id={id}
      aria-selected={selected}
      aria-controls={panelId}
      onClick={onClick}
      className={cn(
        'inline-flex items-center gap-1.5 rounded-lg px-3 py-1.5 text-sm font-medium transition-colors',
        selected ? 'bg-accent-soft text-accent' : 'text-muted hover:bg-elevated hover:text-ink',
      )}
    >
      {children}
    </button>
  )
}
