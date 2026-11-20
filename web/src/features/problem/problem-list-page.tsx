import { Link } from '@tanstack/react-router'
import { Brand } from '../../components/brand'
import { buttonVariants } from '../../components/ui/button-variants'
import { cn } from '../../lib/utils'
import { useSession } from '../auth/queries'
import { difficultyLabels } from './difficulty'

const listColumns = 'grid grid-cols-[1.75rem_minmax(0,1fr)_auto] gap-x-3 px-3.5 sm:px-6 md:grid-cols-[3rem_minmax(0,1.45fr)_minmax(0,1fr)_5rem] md:gap-x-5'

const difficultyStyles: Record<keyof typeof difficultyLabels, string> = {
  DIFFICULTY_UNSPECIFIED: 'bg-elevated text-muted',
  DIFFICULTY_EASY: 'bg-accent-soft text-accent',
  DIFFICULTY_MEDIUM: 'bg-warning-soft text-warning',
  DIFFICULTY_HARD: 'bg-danger-soft text-danger',
}

export type ProblemList = {
  problems?: {
    slug: string
    title: string
    difficulty: keyof typeof difficultyLabels
    tags?: string[]
    no: number
  }[]
  nextAfterNo?: number
}

export function ProblemListPage({ page, afterNo, tag }: { page: ProblemList; afterNo?: string | number; tag?: string }) {
  const session = useSession()
  const problems = page.problems ?? []

  return (
    <>
      <header className="border-b border-line bg-panel">
        <nav aria-label="账号导航" className="mx-auto flex h-16 max-w-6xl items-center justify-between gap-3 px-4 sm:px-8">
          <Brand />
          {session.data ? (
            <Link to="/account" className={buttonVariants({ variant: 'secondary', size: 'sm' })}>我的账户</Link>
          ) : !session.isPending ? (
            <Link
              to="/"
              search={(previous) => ({ ...previous, login: true })}
              replace
              resetScroll={false}
              className={buttonVariants({ variant: 'secondary', size: 'sm' })}
            >
              登录
            </Link>
          ) : null}
        </nav>
      </header>

      <main className="mx-auto max-w-6xl px-4 pt-6 pb-12 sm:px-8 sm:pt-10">
        <header className="flex flex-wrap items-end justify-between gap-4">
          <h1 className="text-3xl font-semibold tracking-tight text-ink sm:text-4xl">题库</h1>
          <p className="flex items-baseline gap-1.5 text-sm text-muted">
            本页 <strong className="font-mono font-medium text-ink tabular-nums">{problems.length}</strong> 题
          </p>
        </header>

        <section aria-label="题目列表" className="mt-5 overflow-hidden rounded-2xl border border-line bg-panel sm:mt-7">
          {tag && (
            <div className="flex flex-wrap items-center justify-between gap-x-4 gap-y-2 border-b border-line px-3.5 py-3 text-sm sm:px-6">
              <span className="min-w-0 rounded-md bg-accent-soft px-2.5 py-1 text-accent wrap-anywhere">标签：{tag}</span>
              <Link to="/" search={{}} className="shrink-0 text-sm text-muted underline underline-offset-4 hover:text-accent">查看全部</Link>
            </div>
          )}
          {problems.length > 0 ? (
            <>
              <div aria-hidden="true" className={cn(listColumns, 'hidden border-b border-line bg-elevated py-3 text-xs font-medium text-muted md:grid')}>
                <span>题号</span><span>题目</span><span>标签</span><span className="text-right">难度</span>
              </div>
              <ul className="divide-y divide-line">
                {problems.map((problem) => (
                  <li key={problem.slug} className={cn(listColumns, 'items-start gap-y-2 py-3.5 transition-colors hover:bg-elevated md:items-center md:py-4')}>
                    <span className="col-start-1 row-start-1 pt-0.5 font-mono text-sm text-muted tabular-nums md:pt-0">{problem.no}</span>
                    <Link
                      to="/problems/$slug"
                      params={{ slug: problem.slug }}
                      className="col-start-2 row-start-1 min-w-0 rounded-sm font-medium leading-6 wrap-anywhere text-ink hover:text-accent"
                    >
                      {problem.title}
                    </Link>
                    {!!problem.tags?.length && (
                      <div className="col-span-2 col-start-2 row-start-2 flex min-w-0 flex-wrap gap-1.5 md:col-span-1 md:col-start-3 md:row-start-1">
                        {problem.tags.map((item) => (
                          <Link
                            key={item}
                            to="/"
                            search={{ tag: item }}
                            aria-current={tag === item ? 'true' : undefined}
                            className={cn(
                              'max-w-full rounded-md border px-2 py-0.5 text-xs leading-5 wrap-anywhere transition-colors',
                              tag === item ? 'border-accent-line bg-accent-soft text-accent' : 'border-line-strong text-muted hover:border-accent-line hover:text-accent',
                            )}
                          >
                            {item}
                          </Link>
                        ))}
                      </div>
                    )}
                    <span className={cn(
                      'col-start-3 row-start-1 justify-self-end rounded-full px-2 py-0.5 text-xs leading-5 md:col-start-4',
                      difficultyStyles[problem.difficulty] ?? difficultyStyles.DIFFICULTY_UNSPECIFIED,
                    )}>
                      {difficultyLabels[problem.difficulty] ?? difficultyLabels.DIFFICULTY_UNSPECIFIED}
                    </span>
                  </li>
                ))}
              </ul>
            </>
          ) : (
            <p className="px-5 py-12 text-center text-sm text-muted">{afterNo ? '这一页没有题目。' : tag ? '此标签下暂无已发布的题目。' : '暂无已发布题目。'}</p>
          )}
          {(afterNo || page.nextAfterNo) ? (
            <nav aria-label="题库分页" className="flex flex-wrap justify-end gap-2 border-t border-line bg-elevated px-3.5 py-3 sm:px-6">
              {afterNo && <Link to="/" search={{ tag }} className={buttonVariants({ variant: 'ghost', size: 'sm' })}>回到第一页</Link>}
              {page.nextAfterNo ? (
                <Link to="/" search={{ afterNo: page.nextAfterNo, tag }} className={buttonVariants({ variant: 'secondary', size: 'sm' })}>
                  下一页 <span aria-hidden="true">→</span>
                </Link>
              ) : null}
            </nav>
          ) : null}
        </section>
      </main>
    </>
  )
}
