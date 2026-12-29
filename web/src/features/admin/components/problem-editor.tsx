import { zodResolver } from '@hookform/resolvers/zod'
import { useEffect, useRef, useState } from 'react'
import { useFieldArray, useForm, useWatch } from 'react-hook-form'
import { Button } from '../../../components/ui/button'
import { Field, FormAlert } from '../../../components/ui/field'
import { Input } from '../../../components/ui/input'
import { ApiError } from '../../../lib/http'
import { authorizedRequest } from '../../auth/session'
import { difficultyLabels } from '../../problem/difficulty'
import { ProblemStatementField, ProblemTestCasesFields, problemTextControl } from './problem-content-fields'
import {
  loadProblemDraft,
  newProblemDraft,
  problemDifficulties,
  publishProblemSchema,
  saveProblemDraft,
  toCreateProblemRequest,
  type ProblemDraft,
} from '../problem-draft'
import { checkProblemBodySize, describeProblemMutationError, requireCurrentProblemSession, type PublishedProblem } from '../problem-mutations'

type ProblemEditorProps = {
  userId: string | undefined
  initialDraft: ProblemDraft | undefined
  onClose: (draft: ProblemDraft | undefined) => void
  onPublished: (problem: PublishedProblem) => void
}

export function ProblemEditor({ userId, initialDraft, onClose, onPublished }: ProblemEditorProps) {
  const [error, setFormError] = useState<string>()
  const [draftSaved, setDraftSaved] = useState<boolean | undefined>(() => (
    initialDraft ? loadProblemDraft(userId) !== undefined : undefined
  ))
  const {
    control,
    getValues,
    handleSubmit,
    register,
    setError,
    formState: { errors, isDirty, isSubmitting },
  } = useForm<ProblemDraft>({
    defaultValues: initialDraft ?? newProblemDraft,
    resolver: zodResolver(publishProblemSchema),
  })
  const samplesArray = useFieldArray({ control, name: 'samples' })
  const hiddenArray = useFieldArray({ control, name: 'hiddenCases' })
  const edgeArray = useFieldArray({ control, name: 'edgeCases' })
  const draft = useWatch({ control })
  const isFunctionMode = Boolean(draft.enableFunctionMode ?? initialDraft?.enableFunctionMode)
  const wasDirty = useRef(false)

  useEffect(() => {
    if (!isDirty && !wasDirty.current) return
    wasDirty.current = isDirty
    const nextDraft = isDirty ? getValues() : initialDraft
    const saved = saveProblemDraft(userId, nextDraft)
    setDraftSaved(nextDraft ? saved : undefined)
  }, [draft, getValues, initialDraft, isDirty, userId])

  const submit = handleSubmit(async (values) => {
    setFormError(undefined)
    try {
      requireCurrentProblemSession(userId)
      const body = toCreateProblemRequest(values)
      checkProblemBodySize(body)
      const problem = await authorizedRequest<PublishedProblem>('/v1/admin/problems', {
        method: 'POST',
        body,
      })
      if (!problem?.slug || !problem.no) throw new Error('服务器未返回已发布题目的信息。')
      saveProblemDraft(userId, undefined)
      onPublished(problem)
    } catch (failure) {
      if (failure instanceof ApiError && failure.status === 409) {
        setError('slug', { type: 'server', message: '此 Slug 已被使用，请换一个。' })
        return
      }
      setFormError(describeProblemMutationError(failure, '发布'))
    }
  })

  return (
    <section aria-labelledby="problem-editor-title" className="max-w-3xl space-y-5">
      <header className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h2 id="problem-editor-title" className="text-xl font-semibold text-ink">新建题目</h2>
          {draftSaved !== undefined && (
            <p role="status" className={`mt-1 text-sm ${draftSaved ? 'text-muted' : 'text-warning'}`}>
              {draftSaved ? '草稿已保存在此浏览器' : '浏览器无法保存草稿，刷新前请保留页面。'}
            </p>
          )}
        </div>
        <Button
          variant="ghost"
          disabled={isSubmitting}
          onClick={() => onClose(isDirty ? getValues() : initialDraft)}
        >
          返回列表
        </Button>
      </header>

      <form onSubmit={(event) => { void submit(event) }} noValidate aria-label="发布题目">
        <fieldset disabled={isSubmitting} className="space-y-6">
          {error && <FormAlert>{error}</FormAlert>}
          <div className="grid gap-x-4 gap-y-5 rounded-xl border border-line bg-panel p-5 sm:grid-cols-2 sm:p-6">
            <Field label="标题" htmlFor="problem-title" error={errors.title?.message}>
              <Input id="problem-title" {...register('title')} aria-invalid={!!errors.title} />
            </Field>
            <Field label="Slug" htmlFor="problem-slug" error={errors.slug?.message} hint="题目链接使用此标识，例如 add-two-numbers。">
              <Input
                id="problem-slug"
                {...register('slug')}
                className="font-mono"
                autoCapitalize="none"
                spellCheck={false}
                aria-invalid={!!errors.slug}
                aria-describedby={errors.slug ? 'problem-slug-error' : 'problem-slug-hint'}
              />
            </Field>
            <Field label="难度" htmlFor="problem-difficulty">
              <select id="problem-difficulty" {...register('difficulty')} className={problemTextControl}>
                {problemDifficulties.map((difficulty) => (
                  <option value={difficulty} key={difficulty}>{difficultyLabels[difficulty]}</option>
                ))}
              </select>
            </Field>
            <Field label="判题模式" htmlFor="problem-enable-function-mode" hint="所有题目默认支持 ACM 模式；勾选后用户可切换至核心代码模式。">
              <label className="flex h-10 cursor-pointer items-center gap-2.5 rounded-lg border border-line-strong bg-panel px-3 text-sm text-ink">
                <input
                  id="problem-enable-function-mode"
                  type="checkbox"
                  {...register('enableFunctionMode')}
                  className="size-4 rounded border-line-strong accent-accent"
                />
                同时开启核心代码（LeetCode）模式
              </label>
            </Field>
            <Field label="标签" htmlFor="problem-tags" hint="可选，多个标签用逗号分隔。" className="sm:col-span-2">
              <Input id="problem-tags" {...register('tags')} aria-describedby="problem-tags-hint" />
            </Field>
            <Field label="时间限制（ms）" htmlFor="problem-time" error={errors.timeLimitMs?.message}>
              <Input id="problem-time" type="number" min={1} {...register('timeLimitMs')} aria-invalid={!!errors.timeLimitMs} />
            </Field>
            <Field label="内存限制（KB）" htmlFor="problem-memory" error={errors.memoryLimitKb?.message}>
              <Input id="problem-memory" type="number" min={1} {...register('memoryLimitKb')} aria-invalid={!!errors.memoryLimitKb} />
            </Field>
            <ProblemStatementField registration={register('statementMd')} error={errors.statementMd?.message} className="sm:col-span-2" />
          </div>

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
            errors={{
              samples: errors.samples?.message,
              hiddenCases: errors.hiddenCases?.message,
              edgeCases: errors.edgeCases?.message,
            }}
          />

          {isFunctionMode ? (
            <>
              <section aria-labelledby="problem-templates-title" className="space-y-4 rounded-xl border border-line bg-panel p-5 sm:p-6">
                <div>
                  <h3 id="problem-templates-title" className="font-semibold">起始代码模板（必填）</h3>
                  <p className="mt-1 text-xs text-muted">展示给做题用户的骨架：Python 统一使用 <code>class Solution:</code> + 驼峰方法名；Go 统一使用顶层驼峰 <code>func</code>（无需写 <code>package main</code>）。</p>
                </div>
                <div className="grid gap-4 sm:grid-cols-2">
                  <Field label="Python 模板" htmlFor="problem-python" error={errors.pythonTemplate?.message}>
                    <textarea
                      id="problem-python"
                      {...register('pythonTemplate')}
                      rows={6}
                      className={`${problemTextControl} font-mono`}
                      spellCheck={false}
                      aria-invalid={!!errors.pythonTemplate}
                    />
                  </Field>
                  <Field label="Go 模板" htmlFor="problem-go" error={errors.goTemplate?.message}>
                    <textarea
                      id="problem-go"
                      {...register('goTemplate')}
                      rows={6}
                      className={`${problemTextControl} font-mono`}
                      spellCheck={false}
                      aria-invalid={!!errors.goTemplate}
                    />
                  </Field>
                </div>
              </section>
              <section aria-labelledby="problem-drivers-title" className="space-y-4 rounded-xl border border-line bg-panel p-5 sm:p-6">
                <div>
                  <h3 id="problem-drivers-title" className="font-semibold">服务端 Driver（必填）</h3>
                  <p className="mt-1 text-xs text-muted">仅保存在服务端，不向浏览器下发。Driver 须解析同一份 ACM 纯文本用例。Python 须定义 <code>run(mod, raw_input)</code>（可选 <code>PRELUDE</code>）；Go 须实现 <code>package main</code> 下的 <code>func leetgoRun(raw string) (string, error)</code>。</p>
                </div>
                <div className="grid gap-4 sm:grid-cols-2">
                  <Field label="Python Driver" htmlFor="problem-python-driver" error={errors.pythonDriver?.message}>
                    <textarea
                      id="problem-python-driver"
                      {...register('pythonDriver')}
                      rows={8}
                      className={`${problemTextControl} font-mono`}
                      spellCheck={false}
                      aria-invalid={!!errors.pythonDriver}
                    />
                  </Field>
                  <Field label="Go Driver" htmlFor="problem-go-driver" error={errors.goDriver?.message}>
                    <textarea
                      id="problem-go-driver"
                      {...register('goDriver')}
                      rows={8}
                      className={`${problemTextControl} font-mono`}
                      spellCheck={false}
                      aria-invalid={!!errors.goDriver}
                    />
                  </Field>
                </div>
              </section>
            </>
          ) : (
            <details className="rounded-xl border border-line bg-panel p-5 sm:p-6">
              <summary className="cursor-pointer font-semibold">起始代码模板（可选）</summary>
              <div className="mt-4 grid gap-4 sm:grid-cols-2">
                <Field label="Python 模板" htmlFor="problem-python">
                  <textarea id="problem-python" {...register('pythonTemplate')} rows={6} className={`${problemTextControl} font-mono`} spellCheck={false} />
                </Field>
                <Field label="Go 模板" htmlFor="problem-go">
                  <textarea id="problem-go" {...register('goTemplate')} rows={6} className={`${problemTextControl} font-mono`} spellCheck={false} />
                </Field>
              </div>
            </details>
          )}
        </fieldset>

        <div className="sticky bottom-0 mt-3 flex items-center justify-end border-t border-line bg-canvas py-4">
          <Button type="submit" size="lg" loading={isSubmitting}>发布题目</Button>
        </div>
      </form>
    </section>
  )
}
