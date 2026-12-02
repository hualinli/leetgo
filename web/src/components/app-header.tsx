import { Link, useNavigate } from '@tanstack/react-router'
import { ChevronDown, LogOut, User } from 'lucide-react'
import { useEffect, useId, useRef, useState, type ReactNode } from 'react'
import { toast } from 'sonner'
import { useLogout, useSession } from '../features/auth/queries'
import { cn, displayName } from '../lib/utils'
import { Brand } from './brand'
import { Avatar } from './ui/avatar'
import { buttonVariants } from './ui/button-variants'

type AppHeaderProps = {
  compact?: boolean
  actions?: ReactNode
}

export function AppHeader({ compact = false, actions }: AppHeaderProps) {
  const session = useSession()
  const logout = useLogout()
  const navigate = useNavigate()
  const [menuOpen, setMenuOpen] = useState(false)
  const menuRef = useRef<HTMLDivElement>(null)
  const menuId = useId()
  const user = session.data
  const name = user ? displayName(user.nickname, user.email) : ''

  useEffect(() => {
    if (!menuOpen) return

    function handlePointerDown(event: PointerEvent) {
      if (menuRef.current && !menuRef.current.contains(event.target as Node)) {
        setMenuOpen(false)
      }
    }

    function handleKeyDown(event: KeyboardEvent) {
      if (event.key === 'Escape') {
        setMenuOpen(false)
      }
    }

    document.addEventListener('pointerdown', handlePointerDown)
    document.addEventListener('keydown', handleKeyDown)
    return () => {
      document.removeEventListener('pointerdown', handlePointerDown)
      document.removeEventListener('keydown', handleKeyDown)
    }
  }, [menuOpen])

  async function handleLogout() {
    setMenuOpen(false)
    await logout.mutateAsync()
    toast.success('已退出登录')
    await navigate({ to: '/', replace: true })
  }

  return (
    <header className="shrink-0 border-b border-line bg-panel">
      <nav
        aria-label="主导航"
        className={cn(
          'mx-auto flex items-center justify-between gap-3',
          compact
            ? 'h-12 max-w-[96rem] px-4 sm:px-6 lg:px-8'
            : 'h-16 max-w-6xl px-4 sm:px-8',
        )}
      >
        <div className="flex items-center gap-4 sm:gap-6">
          <Link to="/" search={{}} aria-label="LeetGo 题库首页" className="rounded-lg">
            <Brand />
          </Link>
          <Link
            to="/"
            search={{}}
            activeOptions={{ exact: true }}
            activeProps={{ 'aria-current': 'page' as const, className: 'bg-elevated text-ink' }}
            inactiveProps={{ className: 'text-muted hover:bg-elevated hover:text-ink' }}
            className="rounded-lg px-2.5 py-1.5 text-sm font-medium transition-colors"
          >
            题库
          </Link>
        </div>

        <div className="flex items-center gap-2 sm:gap-3">
          {actions}
          {user ? (
            <div ref={menuRef} className="relative">
              <button
                type="button"
                aria-expanded={menuOpen}
                aria-controls={menuOpen ? menuId : undefined}
                aria-label={`账号菜单（${name}）`}
                onClick={() => setMenuOpen((open) => !open)}
                className={cn(
                  'inline-flex items-center gap-2 rounded-xl border border-transparent px-1.5 py-1 text-left transition-colors hover:border-line hover:bg-elevated',
                  menuOpen && 'border-line bg-elevated',
                )}
              >
                <Avatar
                  name={name}
                  src={user.avatarUrl}
                  className={compact ? 'size-7 rounded-lg text-[11px]' : 'size-8 rounded-xl text-xs'}
                />
                {!compact && (
                  <span className="hidden max-w-32 truncate text-[13px] font-medium text-ink sm:inline">
                    {name}
                  </span>
                )}
                <ChevronDown
                  className={cn('size-3.5 text-muted transition-transform', menuOpen && 'rotate-180')}
                  aria-hidden="true"
                />
              </button>

              {menuOpen && (
                <div
                  id={menuId}
                  className="absolute right-0 z-30 mt-2 w-56 rounded-xl border border-line bg-panel p-1.5 shadow-lg"
                >
                  <div className="border-b border-line px-3 py-2">
                    <p className="truncate text-sm font-medium text-ink">{name}</p>
                    <p className="truncate text-xs text-muted">{user.email}</p>
                  </div>
                  <div className="mt-1 space-y-0.5">
                    <Link
                      to="/account"
                      onClick={() => setMenuOpen(false)}
                      className="flex items-center gap-2 rounded-lg px-3 py-2 text-sm text-ink transition-colors hover:bg-elevated"
                    >
                      <User className="size-4 text-muted" aria-hidden="true" />
                      我的账户
                    </Link>
                    <button
                      type="button"
                      disabled={logout.isPending}
                      onClick={() => { void handleLogout() }}
                      className="flex w-full items-center gap-2 rounded-lg px-3 py-2 text-left text-sm text-danger transition-colors hover:bg-danger-soft disabled:opacity-50"
                    >
                      <LogOut className="size-4" aria-hidden="true" />
                      退出登录
                    </button>
                  </div>
                </div>
              )}
            </div>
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
        </div>
      </nav>
    </header>
  )
}
