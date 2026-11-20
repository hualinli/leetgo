import { cva } from 'class-variance-authority'

export const buttonVariants = cva(
  'inline-flex select-none items-center justify-center gap-2 rounded-lg font-medium transition-colors duration-150 disabled:pointer-events-none disabled:opacity-50',
  {
    variants: {
      variant: {
        primary:
          'bg-accent text-accent-ink hover:bg-accent-strong active:bg-accent-strong',
        secondary:
          'border border-line-strong bg-panel text-ink hover:bg-elevated active:bg-hover',
        ghost: 'text-muted hover:bg-elevated hover:text-ink active:bg-hover',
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
