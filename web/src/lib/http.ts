export type ApiErrorPayload = {
  code?: number
  reason?: string
  message?: string
  metadata?: Record<string, string>
  retryAfterSeconds?: number
}

export class ApiError extends Error {
  readonly status: number
  readonly code?: number
  readonly reason?: string
  readonly retryAfterSeconds?: number

  constructor(status: number, payload: ApiErrorPayload = {}) {
    super(payload.message || `请求失败（HTTP ${status}）`)
    this.name = 'ApiError'
    this.status = status
    this.code = payload.code
    this.reason = payload.reason
    this.retryAfterSeconds = payload.retryAfterSeconds
  }
}

export class NetworkError extends Error {
  constructor(cause?: unknown) {
    super('无法连接服务器', { cause })
    this.name = 'NetworkError'
  }
}

const rawBase = import.meta.env.VITE_API_BASE_URL?.trim() ?? ''
export const API_BASE_URL = rawBase.replace(/\/+$/, '')

export type RequestOptions = {
  method?: 'GET' | 'POST' | 'PATCH' | 'PUT' | 'DELETE'
  body?: unknown
  accessToken?: string | null
  signal?: AbortSignal
  headers?: HeadersInit
}

/**
 * Thin typed wrapper around fetch that understands the Kratos HTTP envelope
 * (`{ code, reason, message }`). It deliberately knows nothing about tokens so
 * the auth session module can build on top of it without a cycle.
 */
export async function apiRequest<T>(
  path: string,
  options: RequestOptions = {},
): Promise<T> {
  const response = await apiFetch(path, options)
  if (response.status === 204) return undefined as T

  const text = await response.text()
  if (!text) return undefined as T

  try {
    return JSON.parse(text) as T
  } catch (error) {
    throw new ApiError(response.status, {
      message: '服务返回了无法解析的响应',
      ...(import.meta.env.DEV ? { metadata: { cause: String(error) } } : {}),
    })
  }
}

export async function apiFetch(
  path: string,
  { method = 'GET', body, accessToken, signal, headers }: RequestOptions = {},
): Promise<Response> {
  const requestHeaders = new Headers({ Accept: 'application/json' })
  if (body !== undefined) requestHeaders.set('Content-Type', 'application/json')
  if (accessToken) requestHeaders.set('Authorization', `Bearer ${accessToken}`)
  new Headers(headers).forEach((value, key) => requestHeaders.set(key, value))

  let response: Response
  try {
    response = await fetch(`${API_BASE_URL}${path}`, {
      method,
      headers: requestHeaders,
      body: body === undefined ? undefined : JSON.stringify(body),
      signal,
    })
  } catch (error) {
    if (error instanceof DOMException && error.name === 'AbortError') throw error
    throw new NetworkError(error)
  }

  if (!response.ok) {
    const payload = await readErrorPayload(response)
    const retryAfterSeconds = parseRetryAfterSeconds(response.headers.get('Retry-After'))
    throw new ApiError(response.status, retryAfterSeconds ? { ...payload, retryAfterSeconds } : payload)
  }

  return response
}

function parseRetryAfterSeconds(header: string | null): number | undefined {
  if (!header) return undefined
  const trimmed = header.trim()
  if (!trimmed) return undefined
  if (/^\d+$/.test(trimmed)) {
    const seconds = Number(trimmed)
    return Number.isFinite(seconds) && seconds > 0 ? Math.ceil(seconds) : undefined
  }
  const timestamp = Date.parse(trimmed)
  if (!Number.isFinite(timestamp)) return undefined
  const diffSeconds = Math.ceil((timestamp - Date.now()) / 1000)
  return diffSeconds > 0 ? diffSeconds : undefined
}

async function readErrorPayload(response: Response): Promise<ApiErrorPayload> {
  try {
    const text = await response.text()
    if (!text) return {}
    const parsed: unknown = JSON.parse(text)
    if (parsed && typeof parsed === 'object') {
      const record = parsed as Record<string, unknown>
      return {
        ...(typeof record.code === 'number' ? { code: record.code } : {}),
        ...(typeof record.reason === 'string' ? { reason: record.reason } : {}),
        ...(typeof record.message === 'string' ? { message: record.message } : {}),
      }
    }
    return {}
  } catch {
    return {}
  }
}
