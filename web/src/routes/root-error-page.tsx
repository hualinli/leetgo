import {
  useRouter,
  type ErrorComponentProps,
} from '@tanstack/react-router'
import { useQueryClient } from '@tanstack/react-query'
import { RotateCcw, TriangleAlert } from 'lucide-react'
import { Brand } from '../components/brand'
import { Button } from '../components/ui/button'
import { clearSession } from '../features/auth/session'

export function RootErrorPage({ error }: ErrorComponentProps) {
  const router = useRouter()
  const queryClient = useQueryClient()
  const detail = error instanceof Error ? error.message : String(error)

  return (
    <div className="relative grid min-h-dvh place-items-center overflow-hidden px-5 py-12">
      <div className="relative w-full max-w-md animate-rise text-center">
        <div className="flex justify-center">
          <Brand />
        </div>

        <div className="mt-10 flex justify-center">
          <span className="grid size-11 place-items-center rounded-xl border border-danger-line bg-danger-soft text-danger">
            <TriangleAlert className="size-5" aria-hidden="true" />
          </span>
        </div>
        <h1 className="mt-5 text-2xl font-semibold tracking-[-0.02em] text-ink">
          页面加载失败
        </h1>
        <p className="mt-3 text-sm leading-6 text-muted">
          无法完成这次请求。请检查网络或 API 服务是否正在运行，然后重试。
        </p>

        {import.meta.env.DEV ? (
          <pre className="mt-5 overflow-x-auto rounded-lg border border-danger-line bg-danger-soft p-3 text-left font-mono text-[11px] leading-5 text-danger">
            {detail}
          </pre>
        ) : null}

        <div className="mt-7 flex flex-wrap justify-center gap-3">
          <Button
            size="lg"
            onClick={() => {
              void (async () => {
                await queryClient.invalidateQueries()
                await router.invalidate()
              })()
            }}
          >
            <RotateCcw className="size-4" aria-hidden="true" />
            重试
          </Button>
          <Button
            variant="secondary"
            size="lg"
            onClick={() => {
              clearSession()
              void router.navigate({ to: '/', search: { login: true }, replace: true })
            }}
          >
            重新登录
          </Button>
        </div>
      </div>
    </div>
  )
}
