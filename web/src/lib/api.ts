import type {
  AuthResponse,
  CreateFollowUpPayload,
  CreateFollowUpResponse,
  EditionDetailResponse,
  EditionListResponse,
  FollowUpDetail,
  FollowUpList,
  FollowUpResponse,
  SearchResponse,
  UpdateFollowUpPayload,
} from './types'

export class ApiError extends Error {
  status: number
  code: string
  requestId?: string
  details?: unknown

  constructor(message: string, status: number, code = 'api_error', requestId?: string, details?: unknown) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.code = code
    this.requestId = requestId
    this.details = details
  }
}

interface ErrorEnvelope {
  error?: {
    code?: string
    message?: string
    request_id?: string
    details?: unknown
  }
}

let csrfToken = ''
let unauthorizedHandler: (() => void) | null = null

export function setCSRFToken(token: string): void {
  csrfToken = token
}

export function setUnauthorizedHandler(handler: (() => void) | null): void {
  unauthorizedHandler = handler
}

interface RequestOptions {
  method?: 'GET' | 'POST'
  body?: unknown
  signal?: AbortSignal
  skipUnauthorizedHandler?: boolean
}

async function request<T>(path: string, options: RequestOptions = {}): Promise<T> {
  const method = options.method ?? 'GET'
  const headers: Record<string, string> = { Accept: 'application/json' }
  if (options.body !== undefined) headers['Content-Type'] = 'application/json'
  if (method === 'POST' && csrfToken) headers['X-CSRF-Token'] = csrfToken
  let response: Response
  try {
    response = await fetch(path, {
      method,
      credentials: 'same-origin',
      headers,
      body: options.body !== undefined ? JSON.stringify(options.body) : undefined,
      signal: options.signal,
    })
  } catch (error) {
    if (error instanceof DOMException && error.name === 'AbortError') throw error
    throw new ApiError('无法连接到 Front-line 服务，请检查网络或稍后重试。', 0, 'network_error')
  }
  const text = await response.text()
  let body: unknown = null
  if (text) {
    try {
      body = JSON.parse(text)
    } catch {
      body = null
    }
  }
  if (!response.ok) {
    const env = body as ErrorEnvelope | null
    const message = env?.error?.message || '请求失败（HTTP ' + response.status + '）'
    const err = new ApiError(
      message,
      response.status,
      env?.error?.code || 'http_error',
      env?.error?.request_id,
      env?.error?.details,
    )
    if (response.status === 401 && !options.skipUnauthorizedHandler) unauthorizedHandler?.()
    throw err
  }
  return body as T
}

export const api = {
  login: (username: string, password: string) =>
    request<AuthResponse>('/api/auth/login', {
      method: 'POST',
      body: { username, password },
      skipUnauthorizedHandler: true,
    }),
  logout: () =>
    request<{ ok: boolean }>('/api/auth/logout', { method: 'POST', body: {}, skipUnauthorizedHandler: true }),
  me: (signal?: AbortSignal) => request<AuthResponse>('/api/auth/me', { signal, skipUnauthorizedHandler: true }),
  editions: (limit = 200, offset = 0, signal?: AbortSignal) =>
    request<EditionListResponse>('/api/editions?limit=' + limit + '&offset=' + offset, { signal }),
  edition: (date: string, signal?: AbortSignal) =>
    request<EditionDetailResponse>('/api/editions/' + encodeURIComponent(date), { signal }),
  search: (q: string, signal?: AbortSignal) =>
    request<SearchResponse>('/api/search?q=' + encodeURIComponent(q), { signal }),
  followUps: (limit = 200, offset = 0, signal?: AbortSignal) =>
    request<FollowUpList>('/api/follow-ups?limit=' + limit + '&offset=' + offset, { signal }),
  followUp: (id: string, signal?: AbortSignal) =>
    request<FollowUpDetail>('/api/follow-ups/' + encodeURIComponent(id), { signal }),
  createFollowUp: (payload: CreateFollowUpPayload) =>
    request<CreateFollowUpResponse>('/api/follow-ups', { method: 'POST', body: payload }),
  updateFollowUp: (payload: UpdateFollowUpPayload) =>
    request<FollowUpResponse>('/api/follow-ups/update', { method: 'POST', body: payload }),
  retryFollowUp: (followUpId: string) =>
    request<FollowUpResponse>('/api/follow-ups/retry', { method: 'POST', body: { follow_up_id: followUpId } }),
}

const ALL_PAGE_SIZE = 200
const MAX_PAGE_REQUESTS = 500

// fetchAllEditions loads every published edition page so archive/home/sidebar
// never silently truncate at the first page.
export async function fetchAllEditions(signal?: AbortSignal): Promise<EditionListResponse> {
  const first = await api.editions(ALL_PAGE_SIZE, 0, signal)
  const items = [...first.items]
  const total = first.total
  let requests = 1
  while (items.length < total && requests < MAX_PAGE_REQUESTS) {
    const offset = items.length
    if (offset > 100000) break
    const page = await api.editions(ALL_PAGE_SIZE, offset, signal)
    requests += 1
    if (page.items.length === 0) break
    items.push(...page.items)
  }
  return { items, total }
}

// fetchAllFollowUps loads every follow-up page (stats remain server-global).
export async function fetchAllFollowUps(signal?: AbortSignal): Promise<FollowUpList> {
  const first = await api.followUps(ALL_PAGE_SIZE, 0, signal)
  const items = [...first.items]
  const total = first.stats?.total ?? items.length
  let requests = 1
  while (items.length < total && requests < MAX_PAGE_REQUESTS) {
    const page = await api.followUps(ALL_PAGE_SIZE, items.length, signal)
    requests += 1
    if (page.items.length === 0) break
    items.push(...page.items)
  }
  return { items, stats: first.stats }
}

export function errorMessage(error: unknown): string {
  if (error instanceof ApiError) return error.message
  if (error instanceof Error) return error.message
  return '发生未知错误'
}

export function isUnauthenticated(error: unknown): boolean {
  return error instanceof ApiError && error.status === 401
}
