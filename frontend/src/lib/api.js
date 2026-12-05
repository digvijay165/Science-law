// One place for every call to the backend.
//
// - Base URL is /api/v1 (Vite forwards it to the Go server, see vite.config.js).
// - The short-lived access token is kept in memory only.
// - The refresh token is kept in sessionStorage (cleared when the browser tab closes).
//   It is rotated by the server on every use.
// - On a 401 the client refreshes once and retries the request.
// - Every error is turned into { status, code, en, hi, details } so pages can show it in both languages.
import axios from 'axios'

const REFRESH_KEY = 'le.refresh'
let accessToken = null
let refreshing = null
const listeners = new Set()

// Local development: '/api/v1' (Vite forwards it). Hosted: set VITE_API_BASE at build time,
// e.g. https://legalease-api.onrender.com/api/v1 – it is a public URL, never a secret.
export const API_BASE = (import.meta.env.VITE_API_BASE || '/api/v1').replace(/\/+$/, '')
export const http = axios.create({ baseURL: API_BASE, timeout: 120000 })

export function onSessionChange(fn) {
  listeners.add(fn)
  return () => listeners.delete(fn)
}

export function setSession({ accessToken: at, refreshToken: rt, user }) {
  accessToken = at || null
  if (rt) sessionStorage.setItem(REFRESH_KEY, rt)
  listeners.forEach((fn) => fn({ user }))
}

export function clearSession() {
  accessToken = null
  sessionStorage.removeItem(REFRESH_KEY)
  listeners.forEach((fn) => fn({ user: null }))
}

export function hasRefreshToken() {
  return !!sessionStorage.getItem(REFRESH_KEY)
}

export async function refreshSession() {
  const rt = sessionStorage.getItem(REFRESH_KEY)
  if (!rt) throw new Error('no session')
  if (!refreshing) {
    refreshing = axios
      .post(`${API_BASE}/auth/refresh`, { refreshToken: rt })
      .then((r) => {
        setSession(r.data.data)
        return r.data.data
      })
      .catch((e) => {
        clearSession()
        throw e
      })
      .finally(() => {
        refreshing = null
      })
  }
  return refreshing
}

http.interceptors.request.use((cfg) => {
  if (accessToken) cfg.headers.Authorization = `Bearer ${accessToken}`
  return cfg
})

http.interceptors.response.use(
  (r) => r,
  async (err) => {
    const cfg = err.config
    const isAuthCall = cfg?.url?.startsWith('/auth/')
    if (err.response?.status === 401 && !isAuthCall && !cfg._retried && hasRefreshToken()) {
      cfg._retried = true
      try {
        await refreshSession()
        return http(cfg)
      } catch {
        /* fall through to the normal error */
      }
    }
    return Promise.reject(normalizeError(err))
  },
)

const NETWORK = {
  status: 0,
  code: 'network',
  ...(import.meta.env.VITE_API_BASE
    ? { en: 'Cannot reach the LegalEase server. Please try again in a minute.', hi: 'LegalEase सर्वर से जुड़ नहीं पा रहे। कृपया एक मिनट बाद फिर कोशिश करें।' }
    : { en: 'Cannot reach the LegalEase server. Is the backend running on this computer?', hi: 'LegalEase सर्वर से जुड़ नहीं पा रहे। क्या इस कंप्यूटर पर बैकएंड चल रहा है?' }),
}

export function normalizeError(err) {
  if (err && err.code && err.en) return err // already normalized
  const res = err?.response
  if (!res) return { ...NETWORK }
  // No JSON at all (e.g. a static host with no backend behind /api): treat as unreachable.
  if (typeof res.data === 'string' || res.data == null) return { ...NETWORK, status: res.status }
  const e = res.data?.error
  if (e && typeof e === 'object') {
    return { status: res.status, code: e.code || 'error', en: e.en || 'Something went wrong.', hi: e.hi || 'कुछ गलत हो गया।', details: e.details }
  }
  if (res.status === 502 || res.status === 504) return { ...NETWORK, status: res.status }
  return { status: res.status, code: 'error', en: `Request failed (${res.status}).`, hi: `अनुरोध विफल (${res.status})।` }
}

// Small helpers that return the JSON envelope { data, meta }.
export const api = {
  get: (url, params) => http.get(url, { params }).then((r) => r.data),
  post: (url, body) => http.post(url, body).then((r) => r.data),
  put: (url, body) => http.put(url, body).then((r) => r.data),
  patch: (url, body) => http.patch(url, body).then((r) => r.data),
  del: (url, body) => http.delete(url, { data: body }).then((r) => r.data),
  // multipart upload; fields is an object of extra text fields
  upload: (url, file, fields = {}, onProgress) => {
    const fd = new FormData()
    fd.append('file', file)
    Object.entries(fields).forEach(([k, v]) => fd.append(k, String(v)))
    return http
      .post(url, fd, { onUploadProgress: (e) => onProgress && e.total && onProgress(Math.round((e.loaded * 100) / e.total)) })
      .then((r) => r.data)
  },
  // downloads a protected file and saves it with the given name
  download: async (url, filename) => {
    const r = await http.get(url, { responseType: 'blob' })
    const href = URL.createObjectURL(r.data)
    const a = document.createElement('a')
    a.href = href
    a.download = filename
    document.body.appendChild(a)
    a.click()
    a.remove()
    setTimeout(() => URL.revokeObjectURL(href), 1000)
  },
  blob: (url, body) => http.post(url, body, { responseType: 'blob' }).then((r) => r.data),
}
