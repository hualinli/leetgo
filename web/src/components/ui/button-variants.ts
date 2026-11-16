import { cva } from 'class-variance-authority'

export const buttonVariants = cva(
  'inline-flex select-none items-center justify-center gap-2 rounded-lg font-medium transition-colors duration-150 disabled:pointer-events-none disabled:opacity-50',
  {
    variants: {
      variant: {
        primary:
          'bg-accent text-accent-ink shadow-[0_10px_30px_-14px_var(--color-accent)] hover:bg-[#d4ff7f] active:bg-[#bce85c]',
        secondary:
          'border border-line bg-elevated text-ink hover:border-line-strong hover:bg-white/[0.04]',
        ghost: 'text-muted hover:bg-white/[0.05] hover:text-ink',
        link: 'text-ink underline decoration-line-strong decoration-1 underline-offset-4 hover:decoration-accent',
      },
      size: {
        sm: 'h-9 px-3.5 text-[13px]',
        md: 'h-10 px-4 text-sm',
        lg: 'h-11 px-5 text-sm',
        icon: 'size-9',
      },
    },
    defaultVariants: {
      variant: 'primary',
      size: 'md',
    },
  },
)
