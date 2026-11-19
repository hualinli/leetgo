import { Link } from '@tanstack/react-router'

export function AdminPage() {
  return (
    <main className="mx-auto max-w-3xl px-5 py-10 sm:px-8 sm:py-14">
      <Link to="/problems" search={{}} className="text-sm text-muted hover:text-ink">
        ← 返回题库
      </Link>
      <h1 className="mt-8 text-3xl font-semibold tracking-tight text-ink sm:text-4xl">
        管理后台
      </h1>
    </main>
  )
}
