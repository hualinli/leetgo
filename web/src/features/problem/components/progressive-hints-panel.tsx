import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { CheckCircle2, Clock, Code2, Lightbulb, Loader2, Lock, RefreshCw, Sparkles } from 'lucide-react'
import { useEffect, useState } from 'react'
import { Button } from '../../../components/ui/button'
import { FormAlert } from '../../../components/ui/field'
import {
  describeHintError,
  fetchProblemHints,
  unlockProblemHint,
  type HintItem,
  type ProblemHintState,
  type UnlockProblemHintInput,
} from '../hints'
import type { ProblemMode } from '../submission'
import { ProblemMarkdown } from './markdown'
import type { Language } from './source-editor'

const hintSteps = [
  { level: 1, short: 'L1 方向' },
  { level: 2, short: 'L2 思路' },
  { level: 3, short: 'L3 微提示' },
  { level: 4, short: 'L4 骨架' },
  { level: 5, short: 'L5 题解' },
] as const

export function ProgressiveHintsPanel({
  slug,
  accountId,
  getCodeSnapshot,
  onLoginRequired,
}: {
  slug: string
  accountId?: string
  getCodeSnapshot: () => { mode: ProblemMode; language: Language; source: string }
  onLoginRequired: () => void
}) {
  const queryClient = useQueryClient()
  const queryKey = ['problem-hints', accountId ?? 'guest', slug] as const
  const [confirmL5, setConfirmL5] = useState(false)
  const [cooldownLeft, setCooldownLeft] = useState(0)

  const stateQuery = useQuery({
    queryKey,
    enabled: Boolean(accountId),
    queryFn: ({ signal }) => fetchProblemHints(slug, signal),
    retry: false,
  })

  const state: ProblemHintState | undefined = stateQuery.data?.state
  const serverCooldown = state?.l5CooldownRemainingSec ?? 0
  const [syncedCooldown, setSyncedCooldown] = useState<{ key: string; sec: number }>({
    key: '',
    sec: 0,
  })
  const cooldownKey = `${state?.problemVersionId ?? ''}:${state?.unlockedLevel ?? 0}:${serverCooldown}`
  if (syncedCooldown.key !== cooldownKey) {
    setSyncedCooldown({ key: cooldownKey, sec: serverCooldown })
    setCooldownLeft(serverCooldown)
  }

  useEffect(() => {
    if (cooldownLeft <= 0) return
    const timer = window.setInterval(() => {
      setCooldownLeft((prev) => (prev <= 1 ? 0 : prev - 1))
    }, 1000)
    return () => window.clearInterval(timer)
  }, [cooldownLeft])

  const unlockMutation = useMutation({
    mutationFn: (input: UnlockProblemHintInput) => unlockProblemHint(slug, input),
    onSuccess: (res) => {
      queryClient.setQueryData(queryKey, res)
      if ((res.state.unlockedLevel ?? 0) >= 5) {
        setConfirmL5(false)
      }
    },
  })

  if (!accountId) {
    return (
      <div className="space-y-3 px-5 py-8 text-center sm:px-7">
        <p className="text-sm text-muted">登录后可按 L1～L5 分层解锁渐进式提示，并自动保存解锁进度。</p>
        <Button type="button" variant="secondary" size="sm" onClick={onLoginRequired}>
          登录后查看提示
        </Button>
      </div>
    )
  }

  if (stateQuery.isPending) {
    return <p role="status" className="px-5 py-8 text-sm text-muted sm:px-7">正在加载渐进式提示…</p>
  }

  if (stateQuery.isError || !state) {
    return (
      <div className="space-y-3 px-5 py-6 sm:px-7">
        <FormAlert>{describeHintError(stateQuery.error)}</FormAlert>
        <Button type="button" variant="secondary" size="sm" onClick={() => { void stateQuery.refetch() }}>
          重试
        </Button>
      </div>
    )
  }

  const unlockedLevel = state.unlockedLevel ?? 0
  const hints = state.hints ?? []
  const hasL3 = hints.some((item) => item.level === 3)

  function handleUnlockL3() {
    const snap = getCodeSnapshot()
    unlockMutation.mutate({
      level: 3,
      language: snap.language,
      mode: snap.mode,
      source: snap.source,
    })
  }

  return (
    <div className="space-y-5 px-5 py-6 sm:px-7">
      <div className="rounded-xl border border-line bg-canvas p-3.5">
        <div className="flex items-center justify-between gap-2 text-xs text-muted">
          <span className="inline-flex items-center gap-1.5 font-medium text-ink">
            <Lightbulb className="size-4 text-accent" aria-hidden="true" />
            渐进式提示进度（L1～L5）
          </span>
          <span>已解锁 {unlockedLevel}/5</span>
        </div>
        <ol className="mt-3 grid grid-cols-5 gap-1.5">
          {hintSteps.map((step) => {
            const done = step.level === 3 ? hasL3 : unlockedLevel >= step.level
            return (
              <li
                key={step.level}
                className={`flex items-center justify-center gap-1 rounded-lg border px-1.5 py-1.5 text-[11px] font-medium ${
                  done
                    ? 'border-accent-line bg-accent-soft text-accent'
                    : 'border-line bg-panel text-muted'
                }`}
              >
                {done ? (
                  <CheckCircle2 className="size-3 shrink-0" aria-hidden="true" />
                ) : (
                  <Lock className="size-3 shrink-0" aria-hidden="true" />
                )}
                <span className="truncate">{step.short}</span>
              </li>
            )
          })}
        </ol>
      </div>

      {hints.length > 0 && (
        <div className="space-y-3">
          {hints.map((item) => (
            <HintCard
              key={item.level}
              item={item}
              busy={unlockMutation.isPending}
              onRefreshL3={item.level === 3 ? handleUnlockL3 : undefined}
            />
          ))}
        </div>
      )}

      {unlockMutation.isError && (
        <FormAlert>{describeHintError(unlockMutation.error)}</FormAlert>
      )}

      <div className="space-y-3 rounded-xl border border-line bg-canvas p-4">
        {unlockedLevel === 0 && (
          <div className="flex flex-wrap items-center justify-between gap-3">
            <p className="text-xs text-muted">从 L1 考点方向与复杂度目标开始，不会剧透具体实现。</p>
            <Button
              type="button"
              size="sm"
              disabled={unlockMutation.isPending}
              onClick={() => unlockMutation.mutate({ level: 1 })}
            >
              {unlockMutation.isPending ? <Loader2 className="size-3.5 animate-spin" aria-hidden="true" /> : <Lightbulb className="size-3.5" aria-hidden="true" />}
              解锁 L1 方向提示
            </Button>
          </div>
        )}

        {unlockedLevel === 1 && (
          <div className="flex flex-wrap items-center justify-between gap-3">
            <p className="text-xs text-muted">还需要一点启发？解锁 L2 查看核心不变量与关键思路。</p>
            <Button
              type="button"
              size="sm"
              disabled={unlockMutation.isPending}
              onClick={() => unlockMutation.mutate({ level: 2 })}
            >
              {unlockMutation.isPending ? <Loader2 className="size-3.5 animate-spin" aria-hidden="true" /> : <Lightbulb className="size-3.5" aria-hidden="true" />}
              解锁 L2 核心思路
            </Button>
          </div>
        )}

        {unlockedLevel === 2 && (
          <div className="space-y-3">
            <p className="text-xs text-muted">
              写了一段代码但卡住了？可解锁 <strong>L3 代码行级微提示</strong>（读取当前编辑器代码，仅调用一次模型，不剧透完整代码）；若还未动笔也可直接看 L4 步骤骨架。
            </p>
            <div className="flex flex-wrap items-center gap-2">
              <Button
                type="button"
                size="sm"
                disabled={unlockMutation.isPending}
                onClick={handleUnlockL3}
              >
                {unlockMutation.isPending && unlockMutation.variables?.level === 3 ? (
                  <Loader2 className="size-3.5 animate-spin" aria-hidden="true" />
                ) : (
                  <Sparkles className="size-3.5" aria-hidden="true" />
                )}
                解锁 L3 代码微提示
              </Button>
              <Button
                type="button"
                variant="secondary"
                size="sm"
                disabled={unlockMutation.isPending}
                onClick={() => unlockMutation.mutate({ level: 4 })}
              >
                跳过 L3，解锁 L4 步骤骨架
              </Button>
            </div>
          </div>
        )}

        {unlockedLevel === 3 && (
          <div className="flex flex-wrap items-center justify-between gap-3">
            <p className="text-xs text-muted">仍然没有思路？解锁 L4 查看分步算法骨架（零模型消耗）。</p>
            <Button
              type="button"
              size="sm"
              disabled={unlockMutation.isPending}
              onClick={() => unlockMutation.mutate({ level: 4 })}
            >
              解锁 L4 步骤骨架
            </Button>
          </div>
        )}

        {unlockedLevel === 4 && (
          <div className="space-y-3">
            <p className="text-xs text-muted">
              L5 将直接展示完整参考最优解{state.hasReferenceSolution ? '' : '（本题暂未配置参考标程）'}。建议先根据 L4 骨架独立尝试后再解锁。
            </p>
            <label className="flex cursor-pointer items-center gap-2 text-xs text-ink">
              <input
                type="checkbox"
                checked={confirmL5}
                onChange={(e) => setConfirmL5(e.target.checked)}
                className="size-3.5 rounded border-line-strong text-accent focus:ring-accent"
              />
              我已充分思考，确认解锁 L5 完整参考题解
            </label>
            <div className="flex flex-wrap items-center gap-2">
              <Button
                type="button"
                size="sm"
                disabled={!confirmL5 || cooldownLeft > 0 || unlockMutation.isPending}
                onClick={() => unlockMutation.mutate({ level: 5, confirmL5: true })}
              >
                {cooldownLeft > 0 ? (
                  <>
                    <Clock className="size-3.5" aria-hidden="true" /> 请思考 {cooldownLeft}s 后解锁 L5
                  </>
                ) : (
                  <>
                    <Code2 className="size-3.5" aria-hidden="true" /> 解锁 L5 完整参考解
                  </>
                )}
              </Button>
              {!hasL3 && (
                <Button
                  type="button"
                  variant="ghost"
                  size="sm"
                  disabled={unlockMutation.isPending}
                  onClick={handleUnlockL3}
                >
                  补充 L3 代码微提示
                </Button>
              )}
            </div>
          </div>
        )}

        {unlockedLevel >= 5 && (
          <p className="text-xs text-muted">已解锁本题全部 5 级渐进式提示，建议合上参考解后自己独立重写一遍。</p>
        )}
      </div>
    </div>
  )
}

function HintCard({
  item,
  busy,
  onRefreshL3,
}: {
  item: HintItem
  busy: boolean
  onRefreshL3?: () => void
}) {
  return (
    <section className="space-y-2.5 rounded-xl border border-line bg-panel p-4">
      <header className="flex flex-wrap items-center justify-between gap-2">
        <div className="flex flex-wrap items-center gap-2">
          <h3 className="text-sm font-semibold text-ink">{item.title}</h3>
          {item.level === 3 && item.lineStart ? (
            <span className="rounded-full bg-accent-soft px-2 py-0.5 font-mono text-[11px] font-medium text-accent">
              第 {item.lineStart}{item.lineEnd && item.lineEnd !== item.lineStart ? `–${item.lineEnd}` : ''} 行
            </span>
          ) : null}
          {item.degraded && (
            <span className="rounded-full bg-warning-soft px-2 py-0.5 text-[11px] font-medium text-warning">
              静态降级
            </span>
          )}
        </div>
        {onRefreshL3 && (
          <Button type="button" variant="ghost" size="sm" disabled={busy} onClick={onRefreshL3}>
            <RefreshCw className="size-3.5" aria-hidden="true" /> 按当前代码重新提示
          </Button>
        )}
      </header>

      {item.rootCause && (
        <p className="rounded-lg bg-canvas px-3 py-2 text-xs text-muted">
          <strong className="font-medium text-ink">可疑方向：</strong>{item.rootCause}
        </p>
      )}

      <div className="text-sm">
        <ProblemMarkdown content={item.content} />
      </div>

      {item.codeSource && (
        <div className="rounded-lg border border-line bg-canvas p-3">
          <div className="mb-1.5 text-[11px] font-medium uppercase text-muted">
            参考实现（{item.codeLanguage || 'go'}）
          </div>
          <pre className="overflow-x-auto font-mono text-xs leading-6 text-ink">{item.codeSource}</pre>
        </div>
      )}
    </section>
  )
}
