import { ChevronDown, ChevronRight, Plus, Trash2 } from 'lucide-react'
import { useState } from 'react'
import type { UseFormRegisterReturn } from 'react-hook-form'
import { Button } from '../../../components/ui/button'
import { Field } from '../../../components/ui/field'

export const problemTextControl = 'w-full rounded-lg border border-line-strong bg-panel px-3.5 py-2.5 text-sm text-ink placeholder:text-muted focus:border-accent focus:ring-4 focus:ring-accent-soft'

export function ProblemStatementField({ registration, error, className }: {
  registration: UseFormRegisterReturn
  error?: string
  className?: string
}) {
  return (
    <Field label="题面 Markdown" htmlFor="problem-statement" error={error} className={className}>
      <textarea
        id="problem-statement"
        {...registration}
        rows={8}
        className={`${problemTextControl} font-mono`}
        aria-invalid={!!error}
        aria-describedby={error ? 'problem-statement-error' : undefined}
      />
    </Field>
  )
}

export type TestCaseKind = 'samples' | 'hiddenCases' | 'edgeCases'
export type TestCaseFieldName = `${TestCaseKind}.${number}.${'input' | 'expectedOutput'}`

export type TestCaseGroupControls = {
  fields: readonly { id: string }[]
  onAdd: () => void
  onRemove: (index: number) => void
}

const caseGroupOrder: readonly TestCaseKind[] = ['samples', 'hiddenCases', 'edgeCases']

const caseGroupMeta: Record<TestCaseKind, {
  label: string
  itemLabel: string
  addLabel: string
  description: string
  emptyText?: string
}> = {
  samples: {
    label: '公开样例',
    itemLabel: '样例',
    addLabel: '添加样例',
    description: '向做题用户展示，并用于「试跑」功能。',
  },
  hiddenCases: {
    label: '隐藏用例',
    itemLabel: '隐藏用例',
    addLabel: '添加隐藏用例',
    description: '仅在正式提交判题时执行，不会展示给做题用户。',
    emptyText: '暂无隐藏用例，点击「添加隐藏用例」录入（正式判题时执行，不对用户展示）。',
  },
  edgeCases: {
    label: '边界用例',
    itemLabel: '边界用例',
    addLabel: '添加边界用例',
    description: '用于覆盖空输入、极值或特殊边界场景，同样仅在正式判题时执行。',
    emptyText: '暂无边界用例，点击「添加边界用例」录入（用于覆盖空值、极值等边界场景）。',
  },
}

export function ProblemTestCasesFields({ groups, register, allowEmptySamples = false, errors }: {
  groups: Record<TestCaseKind, TestCaseGroupControls>
  register: (name: TestCaseFieldName) => UseFormRegisterReturn
  allowEmptySamples?: boolean
  errors?: Partial<Record<TestCaseKind, string>>
}) {
  const [activeTab, setActiveTab] = useState<TestCaseKind>('samples')
  const [collapsedIds, setCollapsedIds] = useState<ReadonlySet<string>>(() => new Set())

  const totalCount = caseGroupOrder.reduce((sum, kind) => sum + groups[kind].fields.length, 0)
  const activeFields = groups[activeTab].fields
  const allActiveCollapsed = activeFields.length > 0 && activeFields.every((field) => collapsedIds.has(field.id))

  function toggleCollapse(id: string) {
    setCollapsedIds((prev) => {
      const next = new Set(prev)
      if (next.has(id)) next.delete(id)
      else next.add(id)
      return next
    })
  }

  function toggleCollapseAll() {
    setCollapsedIds((prev) => {
      const next = new Set(prev)
      for (const field of activeFields) {
        if (allActiveCollapsed) next.delete(field.id)
        else next.add(field.id)
      }
      return next
    })
  }

  return (
    <section aria-labelledby="problem-cases-title" className="space-y-4 rounded-xl border border-line bg-panel p-5 sm:p-6">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex items-center gap-2.5">
          <h3 id="problem-cases-title" className="font-semibold">测试用例</h3>
          <span className="rounded-full bg-elevated px-2.5 py-0.5 text-xs font-medium text-muted">共 {totalCount} 组</span>
        </div>
        {activeFields.length > 1 && (
          <Button variant="ghost" size="sm" onClick={toggleCollapseAll}>
            {allActiveCollapsed ? '全部展开' : '全部收起'}
          </Button>
        )}
      </div>

      <div role="tablist" aria-label="测试用例分组" className="flex flex-wrap gap-2 border-b border-line pb-3">
        {caseGroupOrder.map((kind) => {
          const meta = caseGroupMeta[kind]
          const selected = activeTab === kind
          const hasError = !!errors?.[kind]
          return (
            <button
              key={kind}
              type="button"
              role="tab"
              id={`case-tab-${kind}`}
              aria-selected={selected}
              aria-controls={`case-panel-${kind}`}
              onClick={() => setActiveTab(kind)}
              className={`inline-flex items-center gap-2 rounded-lg border px-3 py-1.5 text-sm font-medium transition-colors ${
                selected
                  ? 'border-accent bg-accent-soft text-accent'
                  : 'border-line bg-elevated text-muted hover:text-ink'
              }`}
            >
              <span>{meta.label}</span>
              <span className={`rounded-full px-1.5 py-0.5 text-xs tabular-nums ${
                selected ? 'bg-panel text-accent' : 'bg-panel text-muted'
              }`}
              >
                {groups[kind].fields.length}
              </span>
              {hasError && (
                <span aria-label={`${meta.label}有误`} className="size-2 rounded-full bg-danger" />
              )}
            </button>
          )
        })}
      </div>

      {caseGroupOrder.map((kind) => {
        const meta = caseGroupMeta[kind]
        const group = groups[kind]
        const selected = activeTab === kind
        const allowEmpty = kind !== 'samples' || allowEmptySamples
        const groupError = errors?.[kind]

        return (
          <div
            key={kind}
            id={`case-panel-${kind}`}
            role="tabpanel"
            aria-labelledby={`case-tab-${kind}`}
            hidden={!selected}
            className={selected ? 'space-y-4' : 'hidden'}
          >
            <div className="flex flex-wrap items-center justify-between gap-3">
              <p className="text-xs text-muted">{meta.description}</p>
              <Button variant="secondary" size="sm" onClick={group.onAdd}>
                <Plus className="size-4" aria-hidden="true" /> {meta.addLabel}
              </Button>
            </div>
            {groupError && <p role="alert" className="text-sm text-danger">{groupError}</p>}

            {group.fields.length === 0 ? (
              <p className="rounded-lg border border-dashed border-line px-4 py-6 text-center text-sm text-muted">
                {meta.emptyText}
              </p>
            ) : (
              group.fields.map((field, index) => {
                const collapsed = collapsedIds.has(field.id)
                const bodyId = `${kind}-${field.id}-body`
                return (
                  <div key={field.id} className="space-y-3 rounded-lg border border-line p-4">
                    <div className="flex items-center justify-between gap-2">
                      <h4 className="text-sm font-medium">{meta.itemLabel} {index + 1}</h4>
                      <div className="flex items-center gap-1">
                        <Button
                          variant="ghost"
                          size="sm"
                          aria-expanded={!collapsed}
                          aria-controls={bodyId}
                          aria-label={`${collapsed ? '展开' : '收起'}${meta.itemLabel} ${index + 1}`}
                          onClick={() => toggleCollapse(field.id)}
                        >
                          {collapsed ? (
                            <ChevronRight className="size-4" aria-hidden="true" />
                          ) : (
                            <ChevronDown className="size-4" aria-hidden="true" />
                          )}
                          <span>{collapsed ? '展开' : '收起'}</span>
                        </Button>
                        {(allowEmpty || group.fields.length > 1) && (
                          <Button
                            variant="ghost"
                            size="sm"
                            onClick={() => group.onRemove(index)}
                            aria-label={`删除${meta.itemLabel} ${index + 1}`}
                          >
                            <Trash2 className="size-4" aria-hidden="true" />
                          </Button>
                        )}
                      </div>
                    </div>
                    <div
                      id={bodyId}
                      hidden={collapsed}
                      className={collapsed ? 'hidden' : 'grid gap-3 sm:grid-cols-2'}
                    >
                      <Field label={`${meta.itemLabel} ${index + 1} 输入`} htmlFor={`${kind}-${field.id}-input`}>
                        <textarea
                          id={`${kind}-${field.id}-input`}
                          {...register(`${kind}.${index}.input`)}
                          rows={3}
                          className={`${problemTextControl} font-mono`}
                          spellCheck={false}
                        />
                      </Field>
                      <Field label={`${meta.itemLabel} ${index + 1} 预期输出`} htmlFor={`${kind}-${field.id}-output`}>
                        <textarea
                          id={`${kind}-${field.id}-output`}
                          {...register(`${kind}.${index}.expectedOutput`)}
                          rows={3}
                          className={`${problemTextControl} font-mono`}
                          spellCheck={false}
                        />
                      </Field>
                    </div>
                  </div>
                )
              })
            )}
          </div>
        )
      })}
    </section>
  )
}
