import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useFieldArray, useForm, useWatch } from 'react-hook-form'
import { Button } from '../../../components/ui/button'
import { FormAlert } from '../../../components/ui/field'
import { ApiError } from '../../../lib/http'
import { authorizedRequest } from '../../auth/session'
import type { Problem } from '../../problem/api'
import { ProblemStatementField, ProblemTestCasesFields } from './problem-content-fields'
import { problemContentSchema, type ProblemContent } from '../problem-draft'
import {
  adminProblemPath,
  describeProblemMutationError,
  requireCurrentProblemSession,
  type AdminProblemStatus,
  type PublishedProblem,
} from '../problem-mutations'

type AdminProblemCase = {
  input?: string
  expectedOutput?: string
}

type AdminProblem = Problem & {
  hiddenCases?: AdminProblemCase[]
  edgeCases?: AdminProblemCase[]
  version?: number
  status?: AdminProblemStatus
}

type ProblemEditCallbacks = {
  userId: string | undefined
  onClose: () => void
  onUpdated: (problem: PublishedProblem) => void
}

const patchSchema = problemContentSchema.partial()

export function ProblemEditPanel({ slug, ...callbacks }: ProblemEditCallbacks & { slug: string }) {
  const problem = useQuery({
    queryKey: ['admin', 'problem-detail', slug, callbacks.userId],
    queryFn: ({ signal }) => {
      requireCurrentProblemSession(callbacks.userId)
      return authorizedRequest<AdminProblem>(adminProblemPath(slug), { signal })
    },
    gcTime: 0,
    retry: false,
  })

  if (problem.isSuccess) return <ProblemEditForm problem={problem.data} {...callbacks} />

  const status = problem.error instanceof ApiError ? problem.error.status : undefined
  const canRetry = status !== 401 && status !== 403 && status !== 404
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
          {describeProblemLoadError(problem.error)}
          {canRetry && <Button variant="ghost" size="sm" onClick={() => { void problem.refetch() }}>重试</Button>}
        </FormAlert>
      )}
    </section>
  )
}

function ProblemEditForm({ problem, userId, onClose, onUpdated }: ProblemEditCallbacks & { problem: AdminProblem }) {
  const [initial] = useState<ProblemContent>(() => ({
    statementMd: problem.statementMd,
    samples: normalizeCases(problem.samples),
    hiddenCases: normalizeCases(problem.hiddenCases),
    edgeCases: normalizeCases(problem.edgeCases),
  }))
  const [error, setFormError] = useState<string>()
  const {
    control, handleSubmit, register, setError,
    formState: { errors, isSubmitting },
  } = useForm<ProblemContent>({ defaultValues: initial })
  const samplesArray = useFieldArray({ control, name: 'samples' })
  const hiddenArray = useFieldArray({ control, name: 'hiddenCases' })
  const edgeArray = useFieldArray({ control, name: 'edgeCases' })
  const watched = useWatch({ control })

  const currentValues: ProblemContent = {
    statementMd: watched.statementMd ?? initial.statementMd,
    samples: normalizeCases(watched.samples ?? initial.samples),
    hiddenCases: normalizeCases(watched.hiddenCases ?? initial.hiddenCases),
    edgeCases: normalizeCases(watched.edgeCases ?? initial.edgeCases),
  }
  const hasChanges = Object.keys(problemContentPatch(currentValues, initial)).length > 0

  const submit = handleSubmit(async (values) => {
    setFormError(undefined)
    const patch = problemContentPatch(values, initial)
    const paths = Object.keys(patch)
    if (!paths.length) return

    const validated = patchSchema.safeParse(patch)
    if (!validated.success) {
      for (const issue of validated.error.issues) {
        const field = issue.path[0]
        if (field === 'statementMd' || field === 'samples' || field === 'hiddenCases' || field === 'edgeCases') {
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
      onUpdated({ ...updated, status: problem.status })
    } catch (failure) {
      setFormError(describeProblemMutationError(failure, '保存'))
    }
  })

  return (
    <section aria-labelledby="edit-problem-title" className="max-w-3xl space-y-5">
      <header className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h2 id="edit-problem-title" className="text-xl font-semibold">编辑题目</h2>
          <p className="mt-1 flex flex-wrap items-center gap-2 text-sm text-muted">
            <span>{problem.no}. {problem.title}</span>
            {problem.version !== undefined && (
              <span className="rounded-full bg-elevated px-2 py-0.5 font-mono text-xs text-ink">
                v{problem.version}
              </span>
            )}
            {problem.status === 'PROBLEM_STATUS_ARCHIVED' && (
              <span className="rounded-full bg-elevated px-2 py-0.5 text-xs font-medium text-muted">
                已下架
              </span>
            )}
          </p>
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
          <ProblemTestCasesFields
            groups={{
              samples: {
                fields: samplesArray.fields,
                onAdd: () => samplesArray.append({ input: '', expectedOutput: '' }),
                onRemove: samplesArray.remove,
              },
              hiddenCases: {
                fields: hiddenArray.fields,
                onAdd: () => hiddenArray.append({ input: '', expectedOutput: '' }),
                onRemove: hiddenArray.remove,
              },
              edgeCases: {
                fields: edgeArray.fields,
                onAdd: () => edgeArray.append({ input: '', expectedOutput: '' }),
                onRemove: edgeArray.remove,
              },
            }}
            register={register}
            allowEmptySamples={initial.samples.length === 0}
            errors={{
              samples: errors.samples?.message,
              hiddenCases: errors.hiddenCases?.message,
              edgeCases: errors.edgeCases?.message,
            }}
          />
        </fieldset>
        <div className="sticky bottom-0 mt-3 flex justify-end border-t border-line bg-canvas py-4">
          <Button type="submit" size="lg" disabled={!hasChanges} loading={isSubmitting}>保存新版本</Button>
        </div>
      </form>
    </section>
  )
}

function describeProblemLoadError(error: unknown): string {
  if (error instanceof ApiError) {
    if (error.status === 401) return '登录已失效，请重新登录后再加载题目。'
    if (error.status === 403) return '当前账号无权查看题目完整用例。'
    if (error.status === 404) return '题目已下架或不存在。'
  }
  return error instanceof Error ? error.message : '题目加载失败。'
}

function normalizeCases(cases?: readonly AdminProblemCase[]) {
  return (cases ?? []).map((tc) => ({
    input: tc.input ?? '',
    expectedOutput: tc.expectedOutput ?? '',
  }))
}

function casesEqual(
  current: readonly { input: string; expectedOutput: string }[],
  initial: readonly { input: string; expectedOutput: string }[],
) {
  return current.length === initial.length && current.every((tc, index) => (
    tc.input === initial[index].input && tc.expectedOutput === initial[index].expectedOutput
  ))
}

function problemContentPatch(values: ProblemContent, initial: ProblemContent): Partial<ProblemContent> {
  const patch: Partial<ProblemContent> = {}
  if (values.statementMd !== initial.statementMd) patch.statementMd = values.statementMd
  if (!casesEqual(values.samples, initial.samples)) patch.samples = values.samples
  if (!casesEqual(values.hiddenCases, initial.hiddenCases)) patch.hiddenCases = values.hiddenCases
  if (!casesEqual(values.edgeCases, initial.edgeCases)) patch.edgeCases = values.edgeCases
  return patch
}
