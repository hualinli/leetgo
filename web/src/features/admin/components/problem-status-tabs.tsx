import { adminStatusFilters, type AdminProblemStatusFilter } from '../problem-mutations'

export function AdminStatusFilterTabs({
  value,
  disabled,
  onChange,
}: {
  value: AdminProblemStatusFilter
  disabled: boolean
  onChange: (next: AdminProblemStatusFilter) => void
}) {
  return (
    <div role="tablist" aria-label="按题目状态筛选" className="inline-flex rounded-lg border border-line bg-panel p-1">
      {adminStatusFilters.map((filter) => {
        const selected = value === filter.value
        return (
          <button
            key={filter.value}
            type="button"
            role="tab"
            aria-selected={selected}
            disabled={disabled}
            onClick={() => onChange(filter.value)}
            className={`rounded-md px-3 py-1 text-xs font-medium transition-colors ${
              selected
                ? 'bg-accent-soft text-accent'
                : 'text-muted hover:text-ink'
            }`}
          >
            {filter.label}
          </button>
        )
      })}
    </div>
  )
}
