export type ProblemMode = 'stdin_stdout' | 'function'

export const submissionModeLabels: Record<ProblemMode, string> = {
  stdin_stdout: 'ACM',
  function: '核心代码',
}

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
  mode?: ProblemMode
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

export type SubmissionSummary = {
  id: string
  slug: string
  problemVersionId: string
  language: string
  mode?: ProblemMode
  state: string
  verdict?: string
  createdAt: string
  timeMs?: number
  memoryKb?: number
  passedCases?: number
  totalCases?: number
  judgedAt?: string
}

export type SubmissionDetail = SubmissionReceipt & {
  slug?: string
  problemVersionId?: string
  language?: string
  mode?: ProblemMode
  source?: string
  createdAt?: string
}

export type ListSubmissionsResponse = {
  submissions?: SubmissionSummary[]
  nextCursor?: string
}

export const submissionVerdictLabels: Record<string, string> = {
  AC: '通过',
  WA: '解答错误',
  TLE: '超出时间限制',
  MLE: '超出内存限制',
  OLE: '超出输出限制',
  RE: '运行错误',
  CE: '编译错误',
  SE: '系统错误',
}

export const submissionCaseKindLabels: Record<string, string> = {
  sample: '公开样例',
  hidden: '隐藏用例',
  edge: '边界用例',
}

export const submissionLanguageLabels: Record<string, string> = {
  python: 'Python',
  go: 'Go',
}

export function isSubmissionPending(state: string) {
  return state === 'queued' || state === 'compiling' || state === 'running'
}

export type VerdictTone = 'accent' | 'danger' | 'warning' | 'neutral'

export function verdictTone(verdict?: string): VerdictTone {
  if (verdict === 'AC' || verdict === 'OK') return 'accent'
  if (verdict === 'TLE' || verdict === 'MLE' || verdict === 'OLE') return 'warning'
  if (verdict === 'WA' || verdict === 'RE' || verdict === 'CE' || verdict === 'SE') return 'danger'
  return 'neutral'
}
