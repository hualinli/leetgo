import { ApiError, NetworkError } from '../../lib/http'

export function describeSubmissionError(cause: unknown, remainingSeconds?: number) {
  const waitHint = remainingSeconds && remainingSeconds > 0 ? `请等待 ${remainingSeconds} 秒后重试。` : '请稍后再试。'
  if (cause instanceof NetworkError) return '连接中断，暂时无法确认提交结果；可直接重试（将复用同一次请求标识）。'
  if (cause instanceof ApiError) {
    if (cause.status === 404) return '提交失败，题目已下架或不存在。'
    if (cause.reason === 'ERROR_REASON_SUBMISSION_REQUEST_ID_CONFLICT') {
      return '提交请求标识冲突，请重新提交。'
    }
    if (cause.reason === 'ERROR_REASON_SUBMISSION_UNSUPPORTED_MODE') {
      return '当前题目不支持所选判题模式。'
    }
    if (cause.reason === 'ERROR_REASON_SUBMISSION_DUPLICATE') {
      return `相同代码刚刚已提交，${waitHint}`
    }
    if (cause.reason === 'ERROR_REASON_SUBMISSION_RATE_LIMITED' || cause.status === 429) {
      return `提交过于频繁，${waitHint}`
    }
    if (cause.reason === 'ERROR_REASON_SUBMISSION_INVALID_SOURCE') {
      return '提交失败，源码须包含有效内容，且最多 64 KiB。'
    }
    if (cause.status >= 500) return '服务器暂时不可用，无法确认提交结果；可直接重试（将复用同一次请求标识）。'
  }
  return cause instanceof Error ? `提交失败 · ${cause.message}` : '提交失败，请重试。'
}
