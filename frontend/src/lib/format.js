export function fmtDate(v, lang = 'en') {
  if (!v) return '—'
  const d = new Date(v)
  if (Number.isNaN(d.getTime())) return '—'
  return d.toLocaleDateString(lang === 'hi' ? 'hi-IN' : 'en-IN', { day: 'numeric', month: 'short', year: 'numeric' })
}

export function fmtDateTime(v, lang = 'en') {
  if (!v) return '—'
  const d = new Date(v)
  return d.toLocaleString(lang === 'hi' ? 'hi-IN' : 'en-IN', { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' })
}

export function fmtBytes(n) {
  if (n == null) return '—'
  if (n < 1024) return `${n} B`
  if (n < 1024 * 1024) return `${(n / 1024).toFixed(1)} KB`
  return `${(n / 1024 / 1024).toFixed(1)} MB`
}

export function daysUntil(v) {
  if (!v) return null
  return Math.ceil((new Date(v).getTime() - Date.now()) / 86400000)
}

// SHA-256 computed inside the browser: the file never leaves this computer.
export async function sha256File(file) {
  const buf = await file.arrayBuffer()
  const hash = await crypto.subtle.digest('SHA-256', buf)
  return [...new Uint8Array(hash)].map((b) => b.toString(16).padStart(2, '0')).join('')
}

export function shortHash(h) {
  return h ? `${h.slice(0, 12)}…${h.slice(-6)}` : '—'
}
