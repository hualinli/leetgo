import { Link } from '@tanstack/react-router'
import { Archive, Pencil, RotateCcw } from 'lucide-react'
import { Fragment } from 'react'
import { Button } from '../../../components/ui/button'
import { FormAlert } from '../../../components/ui/field'
import { difficultyLabels } from '../../problem/difficulty'
import {
  describeProblemMutationError,
  type AdminProblemStatus,
  type PublishedProblem,
} from '../problem-mutations'

export type AdminProblemItem = {
  slug: string
  title: string
  difficulty: keyof typeof difficultyLabels
  tags?: string[]
  no: number
  status: AdminProblemStatus
}

export type AdminProblemList = {
  problems?: AdminProblemItem[]
  nextAfterNo?: number
}

export function AdminProblemTable({
  problems,
  busy,
  archiveTarget,
  archivePending,
  archiveError,
  restorePending,
  restoreSlug,
  onEdit,
  onRestore,
  onRequestArchive,
  onCancelArchive,
  onConfirmArchive,
}: {
  problems: AdminProblemItem[]
  busy: boolean
  archiveTarget?: string
  archivePending: boolean
  archiveError?: unknown
  restorePending: boolean
  restoreSlug?: string
  onEdit: (slug: string) => void
  onRestore: (problem: PublishedProblem) => void
  onRequestArchive: (slug: string) => void
  onCancelArchive: () => void
  onConfirmArchive: (problem: PublishedProblem) => void
}) {
  return (
    <div className="overflow-x-auto rounded-xl border border-line bg-panel">
      <table aria-label="题目列表" className="w-full min-w-[46rem] text-left text-sm">
        <thead className="border-b border-line bg-elevated text-muted">
          <tr>
            <th scope="col" className="w-20 px-4 py-3 font-medium">题号</th>
            <th scope="col" className="px-4 py-3 font-medium">题目</th>
            <th scope="col" className="w-24 px-4 py-3 font-medium">状态</th>
            <th scope="col" className="w-24 px-4 py-3 font-medium">难度</th>
            <th scope="col" className="w-48 px-4 py-3 font-medium">标签</th>
            <th scope="col" className="w-52 px-4 py-3 text-right font-medium">操作</th>
          </tr>
        </thead>
        <tbody className="divide-y divide-line">
          {problems.map((problem) => {
            const isArchived = problem.status === 'PROBLEM_STATUS_ARCHIVED'
            const confirming = archiveTarget === problem.slug
            const confirmationId = `archive-confirmation-${problem.slug}`
            return (
              <Fragment key={problem.slug}>
                <tr>
                  <td className="px-4 py-3 font-mono tabular-nums text-muted">{problem.no}</td>
                  <td className="px-4 py-3">
                    {isArchived ? (
                      <span className="font-medium text-ink">{problem.title}</span>
                    ) : (
                      <Link to="/problems/$slug" params={{ slug: problem.slug }} className="font-medium text-ink hover:text-accent">
                        {problem.title}
                      </Link>
                    )}
                    <div className="mt-1 font-mono text-xs text-muted">{problem.slug}</div>
                  </td>
                  <td className="px-4 py-3">
                    <span className={`inline-flex rounded-full px-2 py-0.5 text-xs font-medium ${
                      isArchived
                        ? 'bg-elevated text-muted'
                        : 'bg-accent-soft text-accent'
                    }`}
                    >
                      {isArchived ? '已下架' : '已发布'}
                    </span>
                  </td>
                  <td className="px-4 py-3 text-muted">{difficultyLabels[problem.difficulty]}</td>
                  <td className="px-4 py-3 text-muted">{problem.tags?.join('、') || '—'}</td>
                  <td className="px-4 py-3">
                    <div className="flex justify-end gap-1 whitespace-nowrap">
                      <Button variant="ghost" size="sm" disabled={busy} aria-label={`编辑 ${problem.title}`} onClick={() => onEdit(problem.slug)}>
                        <Pencil className="size-3.5" aria-hidden="true" /> 编辑
                      </Button>
                      {isArchived ? (
                        <Button
                          variant="ghost"
                          size="sm"
                          className="text-accent hover:bg-accent-soft hover:text-accent"
                          disabled={busy}
                          loading={restorePending && restoreSlug === problem.slug}
                          aria-label={`重新上架 ${problem.title}`}
                          onClick={() => onRestore(problem)}
                        >
                          <RotateCcw className="size-3.5" aria-hidden="true" /> 重新上架
                        </Button>
                      ) : (
                        <Button
                          variant="ghost"
                          size="sm"
                          className="text-danger hover:bg-danger-soft hover:text-danger"
                          disabled={busy}
                          aria-label={`下架 ${problem.title}`}
                          aria-expanded={confirming}
                          aria-controls={confirming ? confirmationId : undefined}
                          onClick={() => onRequestArchive(problem.slug)}
                        >
                          <Archive className="size-3.5" aria-hidden="true" /> 下架
                        </Button>
                      )}
                    </div>
                  </td>
                </tr>
                {confirming && (
                  <tr>
                    <td colSpan={6} className="bg-danger-soft px-4 py-4">
                      <section id={confirmationId} aria-label="确认下架" className="space-y-3">
                        <div className="flex flex-wrap items-center justify-between gap-3">
                          <div>
                            <p className="font-semibold">下架「{problem.title}」？</p>
                            <p className="mt-1 text-muted">下架后从公开题库移除，仍可在后台编辑和重新上架，题号和历史版本会保留。</p>
                          </div>
                          <div className="flex gap-2">
                            <Button variant="ghost" size="sm" disabled={archivePending} onClick={onCancelArchive}>取消</Button>
                            <Button
                              variant="secondary"
                              size="sm"
                              className="border-danger-line text-danger hover:bg-danger-soft"
                              loading={archivePending}
                              onClick={() => onConfirmArchive(problem)}
                            >
                              确认下架
                            </Button>
                          </div>
                        </div>
                        {Boolean(archiveError) && <FormAlert>{describeProblemMutationError(archiveError, '下架')}</FormAlert>}
                      </section>
                    </td>
                  </tr>
                )}
              </Fragment>
            )
          })}
        </tbody>
      </table>
    </div>
  )
}
