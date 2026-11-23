export type SubmissionFailedCase = {
  kind: string
  ordinal: number
  input?: string
  expected?: string
  actual?: string
  stderr?: string
  truncated?: boolean
}

export type SubmissionReceipt = {
  id: string
  state: string
  verdict?: string
  timeMs?: number
  memoryKb?: number
  passedCases?: number
  totalCases?: number
  compileOutput?: string
  failedCase?: SubmissionFailedCase
  judgedAt?: string
}

export function isSubmissionPending(state: string) {
  return state === 'queued' || state === 'compiling' || state === 'running'
}
