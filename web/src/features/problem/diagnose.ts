import { ApiError } from '../../lib/http'
import { authorizedEventStream } from '../auth/session'

export interface DiagnoseProgress {
  stage?: string
  message?: string
  round?: number
  maxRounds?: number
  compareCalls?: number
  maxCompareCalls?: number
  verifyCalls?: number
  maxVerifyCalls?: number
}

export interface VerifyFixTrial {
  ordinal?: number
  accepted?: boolean
  verdict?: string
  passedCases?: number
  totalCases?: number
  compileOutput?: string
  failedSummary?: string
}

export interface CompareCaseTrial {
  ordinal?: number
  input?: string
  valid?: boolean
  validationError?: string
  matched?: boolean
  verifiedDiff?: boolean
  userVerdict?: string
  refVerdict?: string
  expected?: string
  actual?: string
  userStderr?: string
  truncated?: boolean
}

export interface VerifiedCounterexample {
  input?: string
  expected?: string
  actual?: string
  userStderr?: string
  truncated?: boolean
}

export interface DiagnoseResult {
  submissionId?: string
  problemVersionId?: string
  foundCounterexample?: boolean
  summary?: string
  rootCause?: string
  suggestion?: string
  lineStart?: number
  lineEnd?: number
  verifiedCounterexample?: VerifiedCounterexample
  roundsUsed?: number
  compareCallsUsed?: number
  promptTokens?: number
  completionTokens?: number
  totalTokens?: number
  durationMs?: number
  budgetExhausted?: boolean
  fixVerified?: boolean
  verifyCallsUsed?: number
  guidance?: string
  attemptNumber?: number
}

export interface DiagnoseStreamHandlers {
  onProgress?: (progress: DiagnoseProgress) => void
  onVerifyTrial?: (trial: VerifyFixTrial) => void
  onCaseTrial?: (trial: CompareCaseTrial) => void
  onResult?: (result: DiagnoseResult) => void
}

interface StreamErrorPayload {
  code?: number
  reason?: string
  message?: string
}

export function describeDiagnosisError(error: unknown): string {
  if (error instanceof ApiError) {
    switch (error.reason) {
      case 'ERROR_REASON_AGENT_QUOTA_EXCEEDED':
        return '今天的 AI 诊断次数已用完，请明天再试。'
      case 'ERROR_REASON_AGENT_PROBLEM_UNSUPPORTED':
      case 'ERROR_REASON_AGENT_REFERENCE_NOT_FOUND':
        return '当前题目暂未接入 WA 教学排查（目前支持「区间和查询」）。'
      case 'ERROR_REASON_AGENT_SUBMISSION_NOT_WA':
        return '仅支持对已判为 WA（答案错误）的提交发起排查。'
      case 'ERROR_REASON_AGENT_NOT_CONFIGURED':
        return '服务端尚未配置 LLM 模型密钥，排查功能暂不可用（刷题与判题不受影响）。'
      case 'ERROR_REASON_AGENT_UNAVAILABLE':
        return '诊断服务暂时不可用，请稍后重试（刷题与判题不受影响）。'
      default:
        if (error.status === 429) return '今天的 AI 诊断次数已用完，请明天再试。'
        if (error.status === 503) return '诊断服务暂时不可用，请稍后重试。'
        return error.message || '诊断请求失败，请稍后重试。'
    }
  }
  if (error instanceof Error) {
    return error.message || '诊断请求失败，请稍后重试。'
  }
  return '诊断请求失败，请稍后重试。'
}

export async function streamWADiagnosis(
  submissionId: string,
  handlers: DiagnoseStreamHandlers,
  signal: AbortSignal,
): Promise<DiagnoseResult | undefined> {
  const response = await authorizedEventStream(
    `/v1/submissions/${encodeURIComponent(submissionId)}/diagnose`,
    signal,
    { method: 'POST' },
  )
  const reader = response.body?.getReader()
  if (!reader) return undefined

  let finalResult: DiagnoseResult | undefined
  try {
    const contentType = response.headers.get('Content-Type')?.split(';')[0].trim().toLowerCase()
    if (contentType !== 'text/event-stream') {
      throw new Error('服务端未返回诊断事件流')
    }

    const decoder = new TextDecoder()
    let buffer = ''
    while (true) {
      const { value, done } = await reader.read()
      if (done) break
      buffer = (buffer + decoder.decode(value, { stream: true })).replaceAll('\r\n', '\n')
      for (let end = buffer.indexOf('\n\n'); end !== -1; end = buffer.indexOf('\n\n')) {
        const frame = buffer.slice(0, end)
        buffer = buffer.slice(end + 2)
        const parsed = parseSSEFrame(frame)
        if (!parsed) continue
        if (parsed.event === 'progress') {
          handlers.onProgress?.(JSON.parse(parsed.data) as DiagnoseProgress)
        } else if (parsed.event === 'verify') {
          handlers.onVerifyTrial?.(JSON.parse(parsed.data) as VerifyFixTrial)
        } else if (parsed.event === 'case') {
          handlers.onCaseTrial?.(JSON.parse(parsed.data) as CompareCaseTrial)
        } else if (parsed.event === 'result') {
          finalResult = JSON.parse(parsed.data) as DiagnoseResult
          handlers.onResult?.(finalResult)
        } else if (parsed.event === 'error') {
          const payload = JSON.parse(parsed.data) as StreamErrorPayload
          throw new ApiError(payload.code ?? 503, payload)
        }
      }
      if (buffer.length > 2 << 20) {
        throw new Error('诊断响应体过大')
      }
    }
    return finalResult
  } finally {
    await reader.cancel().catch(() => undefined)
    reader.releaseLock()
  }
}

function parseSSEFrame(frame: string): { event: string; data: string } | null {
  let event = ''
  const dataLines: string[] = []
  for (const line of frame.split('\n')) {
    if (!line || line.startsWith(':')) continue
    if (line.startsWith('event:')) {
      event = line.slice('event:'.length).trim()
    } else if (line.startsWith('data:')) {
      dataLines.push(line.slice('data:'.length).trimStart())
    }
  }
  if (!event || dataLines.length === 0) return null
  return { event, data: dataLines.join('\n') }
}
