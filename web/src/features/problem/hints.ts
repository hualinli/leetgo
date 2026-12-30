import { ApiError } from '../../lib/http'
import { authorizedRequest } from '../auth/session'
import type { Language } from './components/source-editor'
import type { ProblemMode } from './submission'

export type HintItem = {
  level: number
  title: string
  content: string
  sourceKind?: string
  lineStart?: number
  lineEnd?: number
  rootCause?: string
  codeLanguage?: string
  codeSource?: string
  degraded?: boolean
}

export type ProblemHintState = {
  slug: string
  problemVersionId: string
  unlockedLevel: number
  l3Attempts?: number
  l5CooldownRemainingSec?: number
  hasReferenceSolution?: boolean
  hints?: HintItem[]
  unlockedItem?: HintItem
}

export type UnlockProblemHintInput = {
  level: number
  language?: Language
  mode?: ProblemMode
  source?: string
  confirmL5?: boolean
}

export function fetchProblemHints(slug: string, signal?: AbortSignal) {
  return authorizedRequest<{ state: ProblemHintState }>(
    `/v1/problems/${encodeURIComponent(slug)}/hints`,
    { signal },
  )
}

export function unlockProblemHint(slug: string, input: UnlockProblemHintInput) {
  return authorizedRequest<{ state: ProblemHintState }>(
    `/v1/problems/${encodeURIComponent(slug)}/hints/unlock`,
    {
      method: 'POST',
      body: input,
    },
  )
}

export function describeHintError(error: unknown): string {
  if (error instanceof ApiError) {
    if (error.status === 401) return '登录已失效，请重新登录后查看渐进提示。'
    if (error.status === 429) return '今日 AI 提示/诊断额度已用完，L1/L2/L4/L5 静态提示仍可免费使用。'
    if (error.status === 503) return '渐进式提示服务暂时不可用，不影响正常刷题与提交。'
    if (error.message) return error.message
  }
  return error instanceof Error ? error.message : '操作失败，请稍后重试。'
}
