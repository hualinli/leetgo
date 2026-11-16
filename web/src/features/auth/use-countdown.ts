import { useCallback, useEffect, useState } from 'react'

/** Small self-contained countdown for the verification-code button. */
export function useCountdown(initialSeconds: number) {
  const [remaining, setRemaining] = useState(0)

  useEffect(() => {
    if (remaining <= 0) return
    const timer = window.setTimeout(() => {
      setRemaining((value) => Math.max(0, value - 1))
    }, 1000)
    return () => window.clearTimeout(timer)
  }, [remaining])

  const start = useCallback(() => {
    setRemaining(initialSeconds)
  }, [initialSeconds])

  return { remaining, start }
}
