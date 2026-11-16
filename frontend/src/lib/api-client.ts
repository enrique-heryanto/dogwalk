import { env } from '@/config/env'
import type { ApiErrorBody, FieldError } from '@/types/api'

// Every non-2xx response, plus network failures (status 0), is thrown as an
// ApiError. Branch on `code`, never `message` — the backend may reword messages.
export class ApiError extends Error {
  readonly status: number
  readonly code: string
  readonly details?: FieldError[]

  constructor(status: number, body: ApiErrorBody) {
    super(body.message)
    this.name = 'ApiError'
    this.status = status
    this.code = body.code
    this.details = body.details
  }
}

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  const init: RequestInit = { method, credentials: 'include' }
  if (body instanceof FormData) {
    // Let the browser set the multipart boundary.
    init.body = body
  } else if (body !== undefined) {
    init.headers = { 'Content-Type': 'application/json' }
    init.body = JSON.stringify(body)
  }

  let res: Response
  try {
    res = await fetch(`${env.apiUrl}/api/v1${path}`, init)
  } catch {
    throw new ApiError(0, { code: 'network_error', message: 'could not reach the server' })
  }

  if (res.status === 204) return undefined as T

  const json = await res.json().catch(() => null)
  if (!res.ok) {
    throw new ApiError(
      res.status,
      json?.error ?? { code: 'unexpected_response', message: `request failed with ${res.status}` },
    )
  }
  return json.data as T
}

// Unwraps the {"data": ...} envelope; callers get the payload directly.
export const api = {
  get: <T>(path: string) => request<T>('GET', path),
  post: <T>(path: string, body?: unknown) => request<T>('POST', path, body),
  put: <T>(path: string, body?: unknown) => request<T>('PUT', path, body),
  delete: <T = void>(path: string, body?: unknown) => request<T>('DELETE', path, body),
}

// The session is gone: never had one, or the cookie expired while the page
// was open. Pages redirect to login on this until an auth guard exists.
export const isUnauthenticated = (err: unknown) => err instanceof ApiError && err.status === 401
