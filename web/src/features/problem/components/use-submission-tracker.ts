import { useEffect, useRef } from 'react'
import { ApiError } from '../../../lib/http'
import { authorizedRequest } from '../../auth/session'
import { isSubmissionPending, type SubmissionReceipt } from '../submission'
import { readSubmissionTerminal } from '../submission-events'

const reconnectDelaysMs = [1000, 2000, 4000, 8000]
const maxConsecutiveStatusErrors = 5

type UseSubmissionTrackerOptions = {
  pendingSubmissionId?: string
  signedIn: boolean
  streamGeneration: number
  onResult: (id: string, next: SubmissionReceipt) => void
  onStatusError: (id: string, message: string) => void
  onLoginRequired: () => void
}

export function useSubmissionTracker({
  pendingSubmissionId,
  signedIn,
  streamGeneration,
  onResult,
  onStatusError,
  onLoginRequired,
}: UseSubmissionTrackerOptions) {
  const onResultRef = useRef(onResult)
  const onStatusErrorRef = useRef(onStatusError)
  const onLoginRequiredRef = useRef(onLoginRequired)

  useEffect(() => {
    onResultRef.current = onResult
  }, [onResult])

  useEffect(() => {
    onStatusErrorRef.current = onStatusError
  }, [onStatusError])

  useEffect(() => {
    onLoginRequiredRef.current = onLoginRequired
  }, [onLoginRequired])

  useEffect(() => {
    if (!pendingSubmissionId || !signedIn) return
    const id = pendingSubmissionId
    const controller = new AbortController()
    const { signal } = controller
    let timer: ReturnType<typeof setTimeout> | undefined
    let reconnects = 0
    let consecutiveErrors = 0

    function stop() {
      controller.abort()
      clearTimeout(timer)
    }

    function publishResult(next: SubmissionReceipt) {
      if (signal.aborted) return
      onResultRef.current(id, next)
    }

    function handleAccessError(cause: unknown) {
      if (!(cause instanceof ApiError)) return false
      if (cause.status === 401) {
        onLoginRequiredRef.current()
        return true
      }
      if (cause.status === 404 || cause.status === 403) {
        onStatusErrorRef.current(id, '未找到该提交记录。')
        return true
      }
      return false
    }

    async function connect() {
      if (signal.aborted) return
      try {
        const terminal = await readSubmissionTerminal(id, signal)
        if (terminal) {
          publishResult(terminal)
          return
        }
      } catch (cause) {
        if (signal.aborted || handleAccessError(cause)) return
      }
      if (signal.aborted) return

      // 断线或推送丢失时，以详情接口返回的状态为准。
      try {
        const snapshot = await authorizedRequest<SubmissionReceipt>(`/v1/submissions/${encodeURIComponent(id)}`, { signal })
        if (signal.aborted) return
        if (snapshot?.id !== id) throw new Error('提交详情不匹配')
        publishResult(snapshot)
        if (!isSubmissionPending(snapshot.state)) return
        consecutiveErrors = 0
      } catch (cause) {
        if (signal.aborted || handleAccessError(cause)) return
        consecutiveErrors += 1
        if (consecutiveErrors >= maxConsecutiveStatusErrors) {
          onStatusErrorRef.current(id, '暂无法刷新判题状态，请稍后重试。')
          return
        }
      }
      const delay = reconnectDelaysMs[Math.min(reconnects, reconnectDelaysMs.length - 1)]
      reconnects += 1
      timer = setTimeout(() => { void connect() }, delay)
    }

    window.addEventListener('pagehide', stop)
    void connect()
    return () => {
      window.removeEventListener('pagehide', stop)
      stop()
    }
  }, [pendingSubmissionId, signedIn, streamGeneration])
}
