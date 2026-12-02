const skeletonRows = [0, 1, 2, 3, 4, 5] as const

export function ProblemListSkeleton() {
  return (
    <div role="status" aria-label="正在加载题库">
      <div aria-hidden="true" className="border-b border-line bg-panel">
        <div className="mx-auto flex h-16 max-w-6xl items-center justify-between px-4 sm:px-8">
          <div className="h-8 w-28 animate-pulse rounded-lg bg-elevated" />
          <div className="h-8 w-16 animate-pulse rounded-lg bg-elevated" />
        </div>
      </div>

      <main className="mx-auto max-w-6xl px-4 pt-6 pb-12 sm:px-8 sm:pt-10">
        <div aria-hidden="true" className="flex items-end justify-between gap-4">
          <div className="h-9 w-24 animate-pulse rounded-lg bg-elevated sm:h-10" />
          <div className="h-5 w-28 animate-pulse rounded bg-elevated" />
        </div>

        <section className="mt-5 overflow-hidden rounded-2xl border border-line bg-panel sm:mt-7">
          <div aria-hidden="true" className="hidden border-b border-line bg-elevated px-6 py-3 md:grid md:grid-cols-[3rem_minmax(0,1.45fr)_minmax(0,1fr)_5rem] md:gap-x-5">
            <span className="h-4 w-8 rounded bg-hover" />
            <span className="h-4 w-12 rounded bg-hover" />
            <span className="h-4 w-10 rounded bg-hover" />
            <span className="ml-auto h-4 w-8 rounded bg-hover" />
          </div>
          <ul aria-hidden="true" className="divide-y divide-line">
            {skeletonRows.map((row) => (
              <li
                key={row}
                className="grid grid-cols-[1.75rem_minmax(0,1fr)_auto] items-center gap-x-3 px-3.5 py-4 sm:px-6 md:grid-cols-[3rem_minmax(0,1.45fr)_minmax(0,1fr)_5rem] md:gap-x-5"
              >
                <span className="h-4 w-6 animate-pulse rounded bg-elevated" />
                <span className="h-5 w-3/5 animate-pulse rounded bg-elevated" />
                <span className="hidden h-5 w-24 animate-pulse rounded bg-elevated md:block" />
                <span className="h-5 w-11 justify-self-end animate-pulse rounded-full bg-elevated" />
              </li>
            ))}
          </ul>
        </section>
      </main>
    </div>
  )
}
