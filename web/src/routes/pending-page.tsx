import { Loader2 } from 'lucide-react'
import { Brand } from '../components/brand'

export function PendingPage() {
  return (
    <div className="grid min-h-dvh place-items-center bg-canvas px-5">
      <div className="flex flex-col items-center gap-5 animate-fade">
        <Brand />
        <Loader2 className="size-5 animate-spin text-accent" aria-hidden="true" />
        <p className="font-mono text-[10px] uppercase tracking-[0.2em] text-muted/60">
          正在载入会话
        </p>
      </div>
    </div>
  )
}
