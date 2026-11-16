import { CheckCircle2, Terminal } from 'lucide-react'
import type { ReactNode } from 'react'
import { Brand } from '../../../components/brand'

const codeLines = [
  <>
    <span className="text-[#7dd3fc]">func</span>{' '}
    <span className="text-accent">twoSum</span>(nums []int, target int) []int {'{'}
  </>,
  <>
    {'\t'}seen := make(map[int]int, len(nums))
  </>,
  <>
    {'\t'}<span className="text-[#7dd3fc]">for</span> i, n := range nums {'{'}
  </>,
  <>
    {'\t\t'}<span className="text-[#7dd3fc]">if</span> j, ok := seen[target-n]; ok {'{'}
  </>,
  <>
    {'\t\t\t'}<span className="text-[#7dd3fc]">return</span> []int{'{'}j, i{'}'}
  </>,
  <>
    {'\t\t'}{'}'}
  </>,
  <>
    {'\t\t'}seen[n] = i
  </>,
  <>
    {'\t'}{'}'}
  </>,
  <>
    {'\t'}<span className="text-[#7dd3fc]">return</span>{' '}
    <span className="text-[#f5c86a]">nil</span>
  </>,
  <>{'}'}</>,
]

export function AuthLayout({ children }: { children: ReactNode }) {
  return (
    <div className="relative min-h-dvh overflow-hidden">
      <div className="pointer-events-none absolute inset-0 bg-dotgrid opacity-30 [mask-image:radial-gradient(ellipse_at_top_left,black,transparent_65%)]" aria-hidden="true" />

      <div className="relative grid min-h-dvh lg:grid-cols-[1.04fr_0.96fr]">
        <aside className="relative hidden flex-col overflow-hidden border-r border-line p-10 lg:flex xl:p-14">
          <div
            aria-hidden="true"
            className="pointer-events-none absolute -left-32 top-1/4 size-[460px] rounded-full bg-accent/[0.055] blur-[130px]"
          />

          <div className="relative">
            <Brand />
          </div>

          <div className="relative my-auto max-w-[36rem] py-14">
            <p className="font-mono text-[11px] font-medium uppercase tracking-[0.24em] text-accent">
              LeetGo · Online Judge
            </p>
            <h1 className="mt-5 text-[2.6rem] font-semibold leading-[1.16] tracking-[-0.035em] text-balance text-ink xl:text-[3.1rem]">
              把每一道题，
              <br />
              刷成你的<span className="text-accent">底气</span>。
            </h1>
            <p className="mt-6 max-w-md text-[15px] leading-7 text-muted">
              一个面向算法训练的在线评测平台。创建账号，保存每一次通过，让下一场面试更有把握。
            </p>

            <div className="mt-8 flex flex-wrap gap-2 font-mono text-[11px] text-muted/80">
              {['JWT 会话', '令牌自动续期', '多标签同步'].map((item) => (
                <span
                  key={item}
                  className="rounded-full border border-line bg-white/[0.015] px-2.5 py-1"
                >
                  {item}
                </span>
              ))}
            </div>

            <div
              aria-hidden="true"
              className="relative mt-10 overflow-hidden rounded-2xl border border-line bg-panel/80 shadow-[0_40px_120px_-60px_rgba(0,0,0,1)]"
            >
              <div className="flex items-center justify-between border-b border-line px-4 py-2.5 font-mono text-[10.5px] uppercase tracking-[0.16em] text-muted/70">
                <span className="flex items-center gap-2">
                  <span className="flex gap-1.5" aria-hidden="true">
                    <span className="size-2 rounded-full bg-[#ff5f57]/60" />
                    <span className="size-2 rounded-full bg-[#febc2e]/60" />
                    <span className="size-2 rounded-full bg-[#28c840]/60" />
                  </span>
                  solution.go
                </span>
                <Terminal className="size-3.5" aria-hidden="true" />
              </div>
              <pre className="overflow-x-auto px-5 py-5 font-mono text-[12px] leading-6 text-[#c5cedd]">
                <code>
                  {codeLines.map((line, index) => (
                    <div key={index}>{line}</div>
                  ))}
                </code>
              </pre>
              <div className="flex items-center justify-between border-t border-line px-4 py-3 font-mono text-[11px]">
                <span className="inline-flex items-center gap-1.5 text-accent">
                  <CheckCircle2 className="size-3.5" aria-hidden="true" />
                  Accepted
                </span>
                <span className="text-muted/70">12 / 12 cases · 0 ms</span>
              </div>
            </div>
          </div>

          <div className="relative flex items-center gap-4 font-mono text-[10px] uppercase tracking-[0.2em] text-muted/50">
            <span>Auth module</span>
            <span className="h-px flex-1 bg-line" aria-hidden="true" />
            <span>v0.1</span>
          </div>
        </aside>

        <main className="relative flex min-h-dvh flex-col">
          <div className="flex items-center justify-between px-5 py-5 sm:px-8 lg:hidden">
            <Brand />
            <span className="font-mono text-[10px] uppercase tracking-[0.18em] text-muted/60">
              auth v0.1
            </span>
          </div>

          <div className="flex flex-1 items-start justify-center px-5 pb-10 pt-2 sm:items-center sm:px-8 sm:py-10 lg:px-12">
            <div className="my-auto w-full max-w-[440px] animate-rise rounded-2xl border border-line bg-panel/75 p-6 shadow-[0_40px_120px_-70px_rgba(0,0,0,1)] backdrop-blur-sm sm:p-8">
              {children}
            </div>
          </div>

          <footer className="flex items-center justify-between gap-4 px-5 py-5 font-mono text-[10px] uppercase tracking-[0.18em] text-muted/45 sm:px-8 lg:px-12">
            <span>LeetGo · Online Judge</span>
            <span>注册 / 登录已开放</span>
          </footer>
        </main>
      </div>
    </div>
  )
}
