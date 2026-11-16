import { CircleAlert } from 'lucide-react'
import type { ReactNode } from 'react'
import { cn } from '../../lib/utils'

type FieldProps = {
  label: string
  htmlFor: string
  error?: string
  hint?: ReactNode
  action?: ReactNode
  className?: string
  children: ReactNode
}

export function Field({
  label,
  htmlFor,
  error,
  hint,
  action,
  className,
  children,
}: FieldProps) {
  return (
    <div className={cn('space-y-2', className)}>
      <div className="flex items-baseline justify-between gap-3">
        <label
          htmlFor={htmlFor}
          className="text-[13px] font-medium text-ink/90"
        >
          {label}
        </label>
        {action}
      </div>
      {children}
      {error ? (
        <p
          id={`${htmlFor}-error`}
          role="alert"
          className="flex items-center gap-1.5 text-xs text-danger"
        >
          <CircleAlert className="size-3.5 shrink-0" aria-hidden="true" />
          {error}
        </p>
      ) : hint ? (
        <div id={`${htmlFor}-hint`} className="text-xs leading-5 text-muted/80">
          {hint}
        </div>
      ) : null}
    </div>
  )
}

type AlertProps = {
  children: ReactNode
  className?: string
}

export function FormAlert({ children, className }: AlertProps) {
  return (
    <div
      role="alert"
      className={cn(
        'flex items-start gap-2.5 rounded-lg border border-danger/25 bg-danger/[0.07] px-3.5 py-3 text-[13px] leading-5 text-[#ffb3b3]',
        className,
      )}
    >
      <CircleAlert
        className="mt-0.5 size-4 shrink-0 text-danger"
        aria-hidden="true"
      />
      <span>{children}</span>
    </div>
  )
}
