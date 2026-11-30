import { authorizedEventStream } from '../auth/session'
import type { SubmissionReceipt } from './submission'

export async function readSubmissionTerminal(id: string, signal: AbortSignal): Promise<SubmissionReceipt | undefined> {
  const response = await authorizedEventStream(`/v1/submissions/${encodeURIComponent(id)}/events`, signal)
  const reader = response.body?.getReader()
  if (!reader) return
  try {
    if (response.headers.get('Content-Type')?.split(';')[0].trim().toLowerCase() !== 'text/event-stream') return

    const decoder = new TextDecoder()
    let buffer = ''
    while (true) {
      const { value, done } = await reader.read()
      if (done) return
      buffer = (buffer + decoder.decode(value, { stream: true })).replaceAll('\r\n', '\n')
      for (let end = buffer.indexOf('\n\n'); end !== -1; end = buffer.indexOf('\n\n')) {
        const frame = buffer.slice(0, end)
        buffer = buffer.slice(end + 2)
        if (!frame.startsWith('event: terminal\ndata: ')) continue
        const result = JSON.parse(frame.slice('event: terminal\ndata: '.length)) as SubmissionReceipt
        if (result.id === id && (result.state === 'judged' || result.state === 'failed')) return result
      }
      if (buffer.length > 1 << 20) throw new Error('判题事件过大')
    }
  } finally {
    await reader.cancel().catch(() => undefined)
    reader.releaseLock()
  }
}
