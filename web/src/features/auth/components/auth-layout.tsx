import { Link } from '@tanstack/react-router'
import type { ReactNode } from 'react'
import { Brand } from '../../../components/brand'
import { Card } from '../../../components/ui/card'

export function AuthLayout({ children }: { children: ReactNode }) {
  return (
    <main className="mx-auto flex min-h-dvh max-w-xl flex-col items-center justify-center gap-6 px-4 py-8 sm:px-6 sm:py-12">
      <Link to="/" search={{}} aria-label="LeetGo 题库首页" className="rounded-lg">
        <Brand />
      </Link>
      <Card className="w-full max-w-[28rem] p-6 sm:p-8">
        {children}
      </Card>
    </main>
  )
}
