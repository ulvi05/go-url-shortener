export type ShortenResponse = {
  code: string
  short_url: string
}

export type LinkStats = {
  code: string
  target: string
  clicks: number
  created_at: string
  last_clicked_at: string | null
  short_url: string
}

export class ApiError extends Error {
  status: number

  constructor(message: string, status: number) {
    super(message)
    this.status = status
  }
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(path, init)
  const data = await res.json().catch(() => null)

  if (!res.ok) {
    throw new ApiError(data?.error ?? `Server error (${res.status})`, res.status)
  }
  return data as T
}

export function shorten(url: string) {
  return request<ShortenResponse>('/api/shorten', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ url }),
  })
}

export function getStats(code: string) {
  return request<LinkStats>(`/api/links/${encodeURIComponent(code)}`)
}
