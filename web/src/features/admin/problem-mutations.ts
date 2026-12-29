import { ApiError } from '../../lib/http'
import { currentSessionSubject } from '../auth/session'
import type { Problem } from '../problem/api'

export type AdminProblemStatus = 'PROBLEM_STATUS_PUBLISHED' | 'PROBLEM_STATUS_ARCHIVED'
export type AdminProblemStatusFilter = 'all' | AdminProblemStatus

export const adminStatusFilters: readonly { value: AdminProblemStatusFilter; label: string; emptyText: string }[] = [
  { value: 'all', label: '全部', emptyText: '暂无题目。' },
  { value: 'PROBLEM_STATUS_PUBLISHED', label: '已发布', emptyText: '暂无已发布题目。' },
  { value: 'PROBLEM_STATUS_ARCHIVED', label: '已下架', emptyText: '暂无已下架题目。' },
]

export type PublishedProblem = Pick<Problem, 'slug' | 'title' | 'no'> & {
  status?: AdminProblemStatus
}

export function adminProblemPath(slug: string) {
  return `/v1/admin/problems/${encodeURIComponent(slug)}`
}

export function adminProblemRestorePath(slug: string) {
  return `${adminProblemPath(slug)}/restore`
}

const oversizedMessage = '题目请求超过 4 MiB，请缩短题面或用例后重试。'

export function checkProblemBodySize(body: unknown) {
  if (new TextEncoder().encode(JSON.stringify(body)).byteLength > 4 * 1024 * 1024) {
    throw new Error(oversizedMessage)
  }
}

export function requireCurrentProblemSession(userId: string | undefined) {
  if (userId !== currentSessionSubject()) {
    throw new Error('登录账号已切换，请重新进入管理后台。')
  }
}

export function describeProblemMutationError(error: unknown, action: '发布' | '保存' | '下架' | '上架'): string {
  if (error instanceof ApiError) {
    if (error.status === 413) return oversizedMessage
    if (error.status === 401) return `登录已失效，请重新登录后再${action}。`
    if (error.status === 403) return `当前账号无权${action}题目。`
    if (error.status === 404) return '题目已下架或不存在。'
  }
  return error instanceof Error ? error.message : `${action}失败，请重试。`
}
