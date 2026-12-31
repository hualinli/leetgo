import { ApiError } from '../../lib/http'
import { authorizedRequest } from '../auth/session'

export type HackCounterexample = {
  input?: string
  expected?: string
  actual?: string
  userStderr?: string
  truncated?: boolean
}

export type HackReviewResult = {
  submissionId?: string
  problemVersionId?: string
  cached?: boolean
  hacked?: boolean
  verdict?: string
  summary?: string
  complexityAnalysis?: string
  counterexample?: HackCounterexample
  candidateId?: string
  trialsRun?: number
  durationMs?: number
}

export type ReviewAcceptedSubmissionResponse = {
  result?: HackReviewResult
}

export function requestHackReview(submissionId: string) {
  return authorizedRequest<ReviewAcceptedSubmissionResponse>(
    `/v1/submissions/${encodeURIComponent(submissionId)}/hack-review`,
    {
      method: 'POST',
      body: {},
    },
  )
}

export function describeHackReviewError(error: unknown): string {
  if (error instanceof ApiError) {
    switch (error.reason) {
      case 'ERROR_REASON_AGENT_SUBMISSION_NOT_AC':
        return '仅支持对已通过（AC）的提交发起边界 Hack 复核。'
      case 'ERROR_REASON_AGENT_REFERENCE_NOT_FOUND':
      case 'ERROR_REASON_AGENT_PROBLEM_UNSUPPORTED':
        return '该题目当前版本尚未配置已审核标程，暂无法进行沙箱 Hack 对拍。'
      case 'ERROR_REASON_AGENT_QUOTA_EXCEEDED':
        return '今日 AI 诊断 / Hack 复核配额已用完，请明天再试。'
      case 'ERROR_REASON_AGENT_NOT_CONFIGURED':
      case 'ERROR_REASON_AGENT_UNAVAILABLE':
        return 'AI Hack 复核服务当前未配置或暂不可用，不影响正常刷题与提交。'
      default:
        return error.message || 'Hack 复核失败，请稍后重试。'
    }
  }
  return error instanceof Error ? error.message : 'Hack 复核失败，请稍后重试。'
}
