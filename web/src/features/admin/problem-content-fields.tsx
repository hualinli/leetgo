import { Plus, Trash2 } from 'lucide-react'
import type { UseFormRegisterReturn } from 'react-hook-form'
import { Button } from '../../components/ui/button'
import { Field } from '../../components/ui/field'

export const problemTextControl = 'w-full rounded-lg border border-line bg-canvas/70 px-3.5 py-2.5 text-sm text-ink placeholder:text-muted/60 focus:border-accent/60 focus:ring-4 focus:ring-accent/10'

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

type SampleFieldName = `samples.${number}.${'input' | 'expectedOutput'}`

export function ProblemSampleFields({ fields, register, onAdd, onRemove, allowEmpty = false, error }: {
  fields: readonly { id: string }[]
  register: (name: SampleFieldName) => UseFormRegisterReturn
  onAdd: () => void
  onRemove: (index: number) => void
  allowEmpty?: boolean
  error?: string
}) {
  return (
    <section aria-labelledby="problem-samples-title" className="space-y-4 rounded-xl border border-line bg-panel p-5 sm:p-6">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h3 id="problem-samples-title" className="font-semibold">样例</h3>
        <Button variant="secondary" size="sm" onClick={onAdd}>
          <Plus className="size-4" aria-hidden="true" /> 添加样例
        </Button>
      </div>
      {error && <p role="alert" className="text-sm text-danger">{error}</p>}
      {fields.map((field, index) => (
        <div key={field.id} className="space-y-3 rounded-lg border border-line p-4">
          <div className="flex items-center justify-between gap-2">
            <h4 className="text-sm font-medium">样例 {index + 1}</h4>
            {(allowEmpty || fields.length > 1) && (
              <Button variant="ghost" size="sm" onClick={() => onRemove(index)} aria-label={`删除样例 ${index + 1}`}>
                <Trash2 className="size-4" aria-hidden="true" />
              </Button>
            )}
          </div>
          <div className="grid gap-3 sm:grid-cols-2">
            <Field label={`样例 ${index + 1} 输入`} htmlFor={`sample-${field.id}-input`}>
              <textarea id={`sample-${field.id}-input`} {...register(`samples.${index}.input`)} rows={3} className={`${problemTextControl} font-mono`} spellCheck={false} />
            </Field>
            <Field label={`样例 ${index + 1} 预期输出`} htmlFor={`sample-${field.id}-output`}>
              <textarea id={`sample-${field.id}-output`} {...register(`samples.${index}.expectedOutput`)} rows={3} className={`${problemTextControl} font-mono`} spellCheck={false} />
            </Field>
          </div>
        </div>
      ))}
    </section>
  )
}
