import { Link } from '@tanstack/react-router'
import { difficultyLabels } from './difficulty'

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
  return (
    <main className="mx-auto max-w-3xl px-5 py-10 sm:px-8 sm:py-14">
      <Link to="/" className="text-sm text-muted hover:text-ink">
        ← 返回首页
      </Link>
      <h1 className="mt-8 text-3xl font-semibold tracking-tight text-ink sm:text-4xl">
        题库
      </h1>
      {tag && (
        <div className="mt-4 flex items-center gap-4 text-sm">
          <span className="text-muted">标签：{tag}</span>
          <Link to="/problems" search={{}} className="font-medium text-accent">查看全部</Link>
        </div>
      )}
      {page.problems?.length ? (
        <ul className="mt-7 divide-y divide-line border-y border-line">
          {page.problems.map((problem) => (
            <li key={problem.slug} className="py-4">
              <div className="flex items-start justify-between gap-4">
                <Link
                  to="/problems/$slug"
                  params={{ slug: problem.slug }}
                  className="font-medium hover:text-accent"
                >
                  <span className="mr-2 text-sm text-muted">{problem.no}</span>
                  {problem.title}
                </Link>
                <span className="shrink-0 text-sm text-muted">{difficultyLabels[problem.difficulty]}</span>
              </div>
              {!!problem.tags?.length && (
                <div className="mt-2 flex flex-wrap gap-2">
                  {problem.tags.map((item) => (
                    <Link
                      key={item}
                      to="/problems"
                      search={{ tag: item }}
                      className="rounded-full border border-line px-2.5 py-0.5 text-xs text-muted hover:text-accent"
                    >
                      {item}
                    </Link>
                  ))}
                </div>
              )}
            </li>
          ))}
        </ul>
      ) : (
        <p className="mt-7 text-sm text-muted">{afterNo ? '这一页没有题目。' : tag ? '此标签下暂无已发布的题目。' : '暂无已发布的题目。'}</p>
      )}
      {(afterNo || page.nextAfterNo) && (
        <nav aria-label="题库分页" className="mt-6 flex gap-6 text-sm font-medium text-accent">
          {afterNo && <Link to="/problems" search={{ tag }}>回到第一页</Link>}
          {page.nextAfterNo ? <Link to="/problems" search={{ afterNo: page.nextAfterNo, tag }}>下一页</Link> : null}
        </nav>
      )}
    </main>
  )
}
