import { useState } from 'react'
import { cn, initialOf } from '../../lib/utils'

export function Avatar({
  name,
  src,
  className,
}: {
  name: string
  src?: string
  className?: string
}) {
  const [failedSrc, setFailedSrc] = useState<string | null>(null)
  const showImage = Boolean(src) && failedSrc !== src

  if (src && showImage) {
    return (
      <img
        src={src}
        alt=""
        referrerPolicy="no-referrer"
        onError={() => setFailedSrc(src)}
        className={cn('shrink-0 border border-line object-cover', className)}
      />
    )
  }

  return (
    <span
      aria-hidden="true"
      className={cn(
        'grid shrink-0 place-items-center border border-accent-line bg-accent-soft font-mono font-semibold uppercase text-accent',
        className,
      )}
    >
      {initialOf(name)}
    </span>
  )
}
