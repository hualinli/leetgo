import { clsx, type ClassValue } from 'clsx'
import { twMerge } from 'tailwind-merge'

export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs))
}

const dateFormatter = new Intl.DateTimeFormat('zh-CN', {
  dateStyle: 'medium',
  timeStyle: 'short',
})

export function formatDateTime(value?: string | null) {
  if (!value) return '—'
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? '—' : dateFormatter.format(date)
}

export function displayName(nickname: string | undefined, email: string) {
  const trimmed = nickname?.trim()
  return trimmed && trimmed.length > 0 ? trimmed : email.split('@')[0] || email
}

export function initialOf(name: string) {
  return Array.from(name.trim())[0]?.toUpperCase() ?? '?'
}

/**
 * Only allow in-app redirects. Rejects absolute URLs (including protocol
 * relative `//evil.example`) and bouncing back to the auth pages.
 */
export function safeRedirect(raw: string | undefined) {
  if (!raw) return '/'
  const target = raw.trim()
  if (!target.startsWith('/') || target.startsWith('//')) return '/'
  if (target.startsWith('/login') || target.startsWith('/register')) return '/'
  return target
}
