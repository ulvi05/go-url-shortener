import { useEffect, useState, type FormEvent } from 'react'
import { ApiError, getStats, shorten, type LinkStats } from './api'
import './App.css'

const STORAGE_KEY = 'my-link-codes'

function loadCodes(): string[] {
  try {
    const parsed = JSON.parse(localStorage.getItem(STORAGE_KEY) ?? '[]')
    return Array.isArray(parsed) ? parsed : []
  } catch {
    return []
  }
}

function saveCodes(codes: string[]) {
  localStorage.setItem(STORAGE_KEY, JSON.stringify(codes))
}

async function fetchAll(codes: string[]): Promise<{ links: LinkStats[]; codes: string[] }> {
  const results = await Promise.allSettled(codes.map(getStats))
  const links: LinkStats[] = []
  const kept: string[] = []

  results.forEach((r, i) => {
    if (r.status === 'fulfilled') {
      links.push(r.value)
      kept.push(codes[i])
    } else if (!(r.reason instanceof ApiError && r.reason.status === 404)) {
      kept.push(codes[i])
    }
  })
  return { links, codes: kept }
}

export default function App() {
  const [url, setUrl] = useState('')
  const [error, setError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)
  const [links, setLinks] = useState<LinkStats[]>([])
  const [refreshing, setRefreshing] = useState(true)
  const [copied, setCopied] = useState<string | null>(null)

  async function loadLinks() {
    const result = await fetchAll(loadCodes())
    saveCodes(result.codes)
    return result.links
  }

  useEffect(() => {
    let cancelled = false
    loadLinks()
      .then((l) => !cancelled && setLinks(l))
      .finally(() => !cancelled && setRefreshing(false))
    return () => {
      cancelled = true
    }
  }, [])

  async function refresh() {
    setRefreshing(true)
    try {
      setLinks(await loadLinks())
    } finally {
      setRefreshing(false)
    }
  }

  async function handleSubmit(e: FormEvent) {
    e.preventDefault()
    setError(null)
    setSubmitting(true)
    try {
      const { code } = await shorten(url)
      saveCodes([code, ...loadCodes()])
      const stats = await getStats(code)
      setLinks((prev) => [stats, ...prev])
      setUrl('')
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Unknown error')
    } finally {
      setSubmitting(false)
    }
  }

  async function copy(shortUrl: string) {
    await navigator.clipboard.writeText(shortUrl)
    setCopied(shortUrl)
    setTimeout(() => setCopied((c) => (c === shortUrl ? null : c)), 1500)
  }

  return (
    <main className="container">
      <header>
        <h1>URL Shortener</h1>
        <p className="muted">Go + SQLite + React</p>
      </header>

      <form className="shorten-form" onSubmit={handleSubmit}>
        <label htmlFor="url" className="sr-only">
          Long URL
        </label>
        <input
          id="url"
          type="text"
          inputMode="url"
          placeholder="https://a-very-long-link.com/..."
          value={url}
          onChange={(e) => setUrl(e.target.value)}
          aria-invalid={error ? true : undefined}
          aria-describedby={error ? 'url-error' : undefined}
          autoFocus
        />
        <button type="submit" disabled={submitting || url.trim() === ''}>
          {submitting ? 'Shortening…' : 'Shorten'}
        </button>
      </form>
      {error && (
        <p id="url-error" className="error" role="alert">
          {error}
        </p>
      )}

      <section>
        <div className="section-head">
          <h2>My links</h2>
          <button className="secondary" onClick={refresh} disabled={refreshing}>
            {refreshing ? 'Refreshing…' : 'Refresh clicks'}
          </button>
        </div>

        {links.length === 0 ? (
          <p className="muted">No links yet. Shorten one above.</p>
        ) : (
          <ul className="links">
            {links.map((link) => (
              <li key={link.code} className="link">
                <div className="link-main">
                  <a href={link.short_url} target="_blank" rel="noreferrer" className="short">
                    {link.short_url.replace(/^https?:\/\//, '')}
                  </a>
                  <span className="target" title={link.target}>
                    {link.target}
                  </span>
                  <span className="muted small">
                    Created: {formatDate(link.created_at)}
                    {link.last_clicked_at && ` · Last click: ${formatDate(link.last_clicked_at)}`}
                  </span>
                </div>
                <div className="clicks" aria-label={`${link.clicks} ${link.clicks === 1 ? 'click' : 'clicks'}`}>
                  <strong>{link.clicks}</strong>
                  <span className="muted small">{link.clicks === 1 ? 'click' : 'clicks'}</span>
                </div>
                <button className="secondary" onClick={() => copy(link.short_url)}>
                  {copied === link.short_url ? 'Copied ✓' : 'Copy'}
                </button>
              </li>
            ))}
          </ul>
        )}
      </section>
    </main>
  )
}

function formatDate(iso: string) {
  return new Date(iso).toLocaleString('en-GB', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}
