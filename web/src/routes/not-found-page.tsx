import { Link } from '@tanstack/react-router'
import { ArrowLeft, SearchX } from 'lucide-react'
import { Brand } from '../components/brand'
import { buttonVariants } from '../components/ui/button-variants'
import { cn } from '../lib/utils'

export function NotFoundPage() {
  return (
    <div className="relative grid min-h-dvh place-items-center overflow-hidden px-5 py-12">
      <div className="pointer-events-none absolute inset-0 bg-dotgrid opacity-30 [mask-image:radial-gradient(ellipse_at_center,black,transparent_68%)]" />

      <div className="relative w-full max-w-md animate-rise text-center">
        <div className="flex justify-center">
          <Brand />
        </div>

        <p className="mt-10 font-mono text-[11px] uppercase tracking-[0.24em] text-accent">
          404 / Not found
        </p>
        <h1 className="mt-3 text-3xl font-semibold tracking-[-0.03em] text-ink">
          页面不存在
        </h1>
        <p className="mt-3 text-sm leading-6 text-muted">
          链接可能已经失效，或者这个功能还没有开放。
        </p>

        <div className="mt-8 flex flex-wrap justify-center gap-3">
          <Link
            to="/"
            className={cn(buttonVariants({ size: 'lg' }), 'gap-2')}
          >
            <ArrowLeft className="size-4" aria-hidden="true" />
            返回首页
          </Link>
          <Link
            to="/login"
            className={cn(
              buttonVariants({ variant: 'secondary', size: 'lg' }),
              'gap-2',
            )}
          >
            <SearchX className="size-4" aria-hidden="true" />
            去登录
          </Link>
        </div>
      </div>
    </div>
  )
}
