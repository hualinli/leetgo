import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useFieldArray, useForm } from 'react-hook-form'
import { Button } from '../../components/ui/button'
import { FormAlert } from '../../components/ui/field'
import { ApiError, apiRequest } from '../../lib/http'
import { authorizedRequest } from '../auth/session'
import type { Problem } from '../problem/problem-page'
import { ProblemSampleFields, ProblemStatementField } from './problem-content-fields'
import { problemContentSchema, type ProblemContent } from './problem-draft'
import {
  adminProblemPath,
  describeProblemMutationError,
  requireCurrentProblemSession,
  type PublishedProblem,
} from './problem-mutations'

type ProblemEditCallbacks = {
  userId: string | undefined
  onClose: () => void
  onUpdated: (problem: PublishedProblem) => void
}

const patchSchema = problemContentSchema.partial()

export function ProblemEditPanel({ slug, ...callbacks }: ProblemEditCallbacks & { slug: string }) {
  const problem = useQuery({
    queryKey: ['admin', 'problem-detail', slug],
    queryFn: ({ signal }) => apiRequest<Problem>(`/v1/problems/${encodeURIComponent(slug)}`, { signal }),
    gcTime: 0,
    retry: false,
  })

  if (problem.isSuccess) return <ProblemEditForm problem={problem.data} {...callbacks} />

  const unavailable = problem.error instanceof ApiError && problem.error.status === 404
  return (
    <section aria-labelledby="edit-loading-title" className="max-w-3xl space-y-5">
      <header className="flex flex-wrap items-center justify-between gap-3">
        <h2 id="edit-loading-title" className="text-xl font-semibold">编辑题目</h2>
        <Button variant="ghost" onClick={callbacks.onClose}>返回列表</Button>
      </header>
      {problem.isFetching ? (
        <p role="status" className="text-sm text-muted">正在加载题目…</p>
      ) : (
        <FormAlert>
          {unavailable ? '题目已下架或不存在。' : '题目加载失败。'}
          {!unavailable && <Button variant="ghost" size="sm" onClick={() => { void problem.refetch() }}>重试</Button>}
        </FormAlert>
      )}
    </section>
  )
}

function ProblemEditForm({ problem, userId, onClose, onUpdated }: ProblemEditCallbacks & { problem: Problem }) {
  const [initial] = useState<ProblemContent>(() => ({
    statementMd: problem.statementMd,
    samples: (problem.samples ?? []).map((sample) => ({
      input: sample.input ?? '',
      expectedOutput: sample.expectedOutput ?? '',
    })),
  }))
  const [error, setFormError] = useState<string>()
  const {
    control, handleSubmit, register, setError,
    formState: { errors, isDirty, isSubmitting },
  } = useForm<ProblemContent>({ defaultValues: initial })
  const { fields, append, remove } = useFieldArray({ control, name: 'samples' })

  const submit = handleSubmit(async (values) => {
    setFormError(undefined)
    const patch = problemContentPatch(values, initial)
    const paths = Object.keys(patch)
    if (!paths.length) return

    const validated = patchSchema.safeParse(patch)
    if (!validated.success) {
      for (const issue of validated.error.issues) {
        const field = issue.path[0]
        if (field === 'statementMd' || field === 'samples') {
          setError(field, { type: 'validate', message: issue.message })
        }
      }
      return
    }

    try {
      requireCurrentProblemSession(userId)
      const updated = await authorizedRequest<PublishedProblem>(adminProblemPath(problem.slug), {
        method: 'PATCH',
        body: { ...validated.data, updateMask: paths.join(',') },
      })
      if (updated?.slug !== problem.slug || !updated.no) throw new Error('服务器未返回更新后的题目。')
      onUpdated(updated)
    } catch (failure) {
      setFormError(describeProblemMutationError(failure, '保存'))
    }
  })

  return (
    <section aria-labelledby="edit-problem-title" className="max-w-3xl space-y-5">
      <header className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h2 id="edit-problem-title" className="text-xl font-semibold">编辑题目</h2>
          <p className="mt-1 text-sm text-muted">{problem.no}. {problem.title}</p>
        </div>
        <Button variant="ghost" disabled={isSubmitting} onClick={onClose}>返回列表</Button>
      </header>

      <form onSubmit={(event) => { void submit(event) }} noValidate aria-label="编辑题目">
        <fieldset disabled={isSubmitting} className="space-y-6">
          {error && <FormAlert>{error}</FormAlert>}
          <ProblemStatementField
            registration={register('statementMd')}
            error={errors.statementMd?.message}
            className="rounded-xl border border-line bg-panel p-5 sm:p-6"
          />
          <ProblemSampleFields
            fields={fields}
            register={register}
            onAdd={() => append({ input: '', expectedOutput: '' })}
            onRemove={remove}
            allowEmpty={initial.samples.length === 0}
            error={errors.samples?.message}
          />
        </fieldset>
        <div className="sticky bottom-0 mt-3 flex justify-end border-t border-line bg-canvas/95 py-4">
          <Button type="submit" size="lg" disabled={!isDirty} loading={isSubmitting}>保存新版本</Button>
        </div>
      </form>
    </section>
  )
}

function problemContentPatch(values: ProblemContent, initial: ProblemContent): Partial<ProblemContent> {
  const patch: Partial<ProblemContent> = {}
  if (values.statementMd !== initial.statementMd) patch.statementMd = values.statementMd
  if (values.samples.length !== initial.samples.length || values.samples.some((sample, index) => (
    sample.input !== initial.samples[index].input || sample.expectedOutput !== initial.samples[index].expectedOutput
  ))) {
    patch.samples = values.samples
  }
  return patch
}
