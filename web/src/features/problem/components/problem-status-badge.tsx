import { CheckCircle2, CircleDot } from 'lucide-react'
import { formatDateTime } from '../../../lib/utils'
import type { UserProblemStatusItem } from '../problem-status'

export function ProblemStatusIcon({ item }: { item: UserProblemStatusItem }) {
  if (item.status === 'solved') {
    const tooltip = item.firstAcAt ? `已通过 · ${formatDateTime(item.firstAcAt)}` : '已通过'
    return (
      <span role="img" aria-label="已通过" title={tooltip} className="inline-flex text-accent">
        <CheckCircle2 className="size-4" aria-hidden="true" />
      </span>
    )
  }
  if (item.status === 'attempted') {
    return (
      <span role="img" aria-label="尝试过" title="尝试过" className="inline-flex text-warning">
        <CircleDot className="size-4" aria-hidden="true" />
      </span>
    )
  }
  return null
}

export function ProblemStatusBadge({ item }: { item: UserProblemStatusItem }) {
  if (item.status === 'solved') {
    const tooltip = item.firstAcAt ? `首次通过：${formatDateTime(item.firstAcAt)}` : '已通过'
    return (
      <span
        title={tooltip}
        className="inline-flex items-center gap-1 rounded-full border border-accent-line bg-accent-soft px-2.5 py-0.5 text-xs font-medium text-accent"
      >
        <CheckCircle2 className="size-3.5" aria-hidden="true" />
        已通过
      </span>
    )
  }
  if (item.status === 'attempted') {
    return (
      <span className="inline-flex items-center gap-1 rounded-full bg-warning-soft px-2.5 py-0.5 text-xs font-medium text-warning">
        <CircleDot className="size-3.5" aria-hidden="true" />
        尝试过
      </span>
    )
  }
  return null
}
