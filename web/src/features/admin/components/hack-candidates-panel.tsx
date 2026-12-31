import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { CheckCircle2, Loader2, RefreshCw, ShieldAlert, XCircle } from 'lucide-react'
import { useState } from 'react'
import { Button } from '../../../components/ui/button'
import { FormAlert } from '../../../components/ui/field'
import {
  adoptHackCandidate,
  describeAuthoringError,
  dismissHackCandidate,
  listHackCandidates,
  type HackCandidate,
  type HackCandidateStatus,
} from '../authoring'
import { requireCurrentProblemSession } from '../problem-mutations'

const hackCandidatesKey = ['admin', 'hack-candidates'] as const

const statusMeta: Record<HackCandidateStatus, { label: string; cls: string }> = {
  pending: { label: '待审核', cls: 'bg-warning-soft text-warning' },
  adopted: { label: '已采纳升版', cls: 'bg-accent-soft text-accent' },
  dismissed: { label: '已忽略', cls: 'bg-elevated text-muted' },
}

export function HackCandidatesPanel({
  userId,
  onAdopted,
}: {
  userId: string | undefined
  onAdopted: () => void
}) {
  const queryClient = useQueryClient()
  const [statusFilter, setStatusFilter] = useState<string>('pending')
  const [adoptedBanner, setAdoptedBanner] = useState<{ slug: string; version: number }>()

  const query = useQuery({
    queryKey: [...hackCandidatesKey, userId, statusFilter],
    queryFn: ({ signal }) => {
      requireCurrentProblemSession(userId)
      return listHackCandidates(statusFilter, signal)
    },
  })

  const adoptMutation = useMutation({
    mutationFn: (id: string) => {
      requireCurrentProblemSession(userId)
      return adoptHackCandidate(id)
    },
    onSuccess: (res) => {
      setAdoptedBanner({ slug: res.candidate.problemSlug, version: res.newProblemVersion })
      void queryClient.invalidateQueries({ queryKey: hackCandidatesKey })
      onAdopted()
    },
  })

  const dismissMutation = useMutation({
    mutationFn: (id: string) => {
      requireCurrentProblemSession(userId)
      return dismissHackCandidate(id)
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: hackCandidatesKey })
    },
  })

  const items: HackCandidate[] = query.data?.candidates ?? []

  return (
    <section aria-label="Hack 候选用例池" className="space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-line bg-panel px-5 py-4">
        <div>
          <h2 className="flex items-center gap-2 text-lg font-semibold text-ink">
            <ShieldAlert className="size-4 text-warning" aria-hidden="true" />
            Hack 候选用例池
          </h2>
          <p className="mt-1 text-xs text-muted">
            由用户 AC 后触发 LLM Hack 复核并经 go-judge 沙箱实证复现差异的边界用例；采纳后自动发布新版本追加为边界用例（历史 AC 保留原裁决）。
          </p>
        </div>
        <div className="flex items-center gap-2">
          <select
            aria-label="候选状态筛选"
            value={statusFilter}
            onChange={(e) => setStatusFilter(e.target.value)}
            className="rounded-lg border border-line-strong bg-canvas px-2.5 py-1.5 text-xs text-ink"
          >
            <option value="pending">待审核</option>
            <option value="adopted">已采纳</option>
            <option value="dismissed">已忽略</option>
            <option value="all">全部</option>
          </select>
          <Button type="button" variant="secondary" size="sm" onClick={() => { void query.refetch() }}>
            <RefreshCw className="size-3.5" aria-hidden="true" /> 刷新
          </Button>
        </div>
      </div>

      {adoptedBanner && (
        <div role="status" className="rounded-lg border border-accent-line bg-accent-soft px-4 py-3 text-sm text-accent">
          已将反例采纳进题目 <code className="font-mono font-semibold">{adoptedBanner.slug}</code>（已自动发布 v{adoptedBanner.version} 并继承标程与渐进提示）。
        </div>
      )}

      {adoptMutation.isError && <FormAlert>{describeAuthoringError(adoptMutation.error, '采纳候选用例')}</FormAlert>}
      {dismissMutation.isError && <FormAlert>{describeAuthoringError(dismissMutation.error, '忽略候选用例')}</FormAlert>}

      {query.isPending ? (
        <p className="rounded-xl border border-line bg-panel p-6 text-sm text-muted">正在加载候选用例…</p>
      ) : query.isError ? (
        <FormAlert>{describeAuthoringError(query.error, '加载候选用例')}</FormAlert>
      ) : items.length === 0 ? (
        <p className="rounded-xl border border-line bg-panel p-6 text-sm text-muted">当前筛选条件下暂无 Hack 候选用例。</p>
      ) : (
        <div className="space-y-3">
          {items.map((item) => {
            const meta = statusMeta[item.status] ?? statusMeta.pending
            return (
              <article key={item.id} className="space-y-3 rounded-xl border border-line bg-panel p-5">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <div className="flex flex-wrap items-center gap-2">
                    <span className={`rounded-full px-2.5 py-0.5 text-xs font-medium ${meta.cls}`}>
                      {meta.label}
                    </span>
                    <span className="font-semibold text-ink">{item.problemTitle}</span>
                    <code className="font-mono text-xs text-muted">{item.problemSlug}</code>
                    <span className="rounded bg-danger-soft px-1.5 py-0.5 font-mono text-xs text-danger">
                      复现 {item.userVerdict}
                    </span>
                  </div>
                  {item.status === 'pending' && (
                    <div className="flex items-center gap-2">
                      <Button
                        type="button"
                        size="sm"
                        disabled={adoptMutation.isPending || dismissMutation.isPending}
                        onClick={() => adoptMutation.mutate(item.id)}
                      >
                        {adoptMutation.isPending && adoptMutation.variables === item.id ? (
                          <Loader2 className="size-3.5 animate-spin" aria-hidden="true" />
                        ) : (
                          <CheckCircle2 className="size-3.5" aria-hidden="true" />
                        )}
                        采纳并升版加入边界用例
                      </Button>
                      <Button
                        type="button"
                        variant="secondary"
                        size="sm"
                        disabled={adoptMutation.isPending || dismissMutation.isPending}
                        onClick={() => dismissMutation.mutate(item.id)}
                      >
                        <XCircle className="size-3.5" aria-hidden="true" />
                        忽略
                      </Button>
                    </div>
                  )}
                </div>

                {item.analysis && (
                  <p className="text-xs text-muted">{item.analysis}</p>
                )}

                <div className="grid gap-2 sm:grid-cols-3">
                  <div className="rounded-lg border border-line bg-canvas p-2.5">
                    <p className="text-[11px] font-medium text-muted">Hack 输入</p>
                    <pre className="mt-1 overflow-x-auto font-mono text-xs text-ink">{item.input || '（空）'}</pre>
                  </div>
                  <div className="rounded-lg border border-line bg-canvas p-2.5">
                    <p className="text-[11px] font-medium text-muted">标程期望输出</p>
                    <pre className="mt-1 overflow-x-auto font-mono text-xs text-ink">{item.expectedOutput || '（空）'}</pre>
                  </div>
                  <div className="rounded-lg border border-line bg-canvas p-2.5">
                    <p className="text-[11px] font-medium text-muted">用户实际输出</p>
                    <pre className="mt-1 overflow-x-auto font-mono text-xs text-ink">{item.actualOutput || '（空）'}</pre>
                  </div>
                </div>
              </article>
            )
          })}
        </div>
      )}
    </section>
  )
}
