// Who is signed in. Restores the session after a page reload using the refresh token.
import { createContext, useCallback, useContext, useEffect, useMemo, useState } from 'react'
import { api, clearSession, hasRefreshToken, onSessionChange, refreshSession, setSession } from '../lib/api.js'

const AuthContext = createContext(null)
const STATE_KEY = 'le.state'

export function AuthProvider({ children }) {
  const [user, setUser] = useState(null)
  const [ready, setReady] = useState(false)
  const [stateCode, setStateCodeRaw] = useState(() => localStorage.getItem(STATE_KEY) || '')

  useEffect(() => onSessionChange(({ user: u }) => setUser((prev) => (u === undefined ? prev : u ?? null))), [])

  useEffect(() => {
    if (!hasRefreshToken()) {
      setReady(true)
      return
    }
    refreshSession()
      .then((d) => setUser(d.user))
      .catch(() => setUser(null))
      .finally(() => setReady(true))
  }, [])

  const setStateCode = useCallback(
    async (code) => {
      localStorage.setItem(STATE_KEY, code)
      setStateCodeRaw(code)
      if (user) {
        try {
          const r = await api.patch('/me', { stateCode: code })
          setUser(r.data)
        } catch {
          /* local choice still applies */
        }
      }
    },
    [user],
  )

  const value = useMemo(
    () => ({
      user,
      ready,
      role: user?.role || 'guest',
      stateCode: stateCode || user?.stateCode || '',
      setStateCode,
      async login(email, password) {
        const r = await api.post('/auth/login', { email, password })
        setSession(r.data)
        setUser(r.data.user)
        return r.data.user
      },
      async register(body) {
        const r = await api.post('/auth/register', body)
        setSession(r.data)
        setUser(r.data.user)
        return r.data.user
      },
      async logout() {
        const rt = sessionStorage.getItem('le.refresh')
        try {
          if (rt) await api.post('/auth/logout', { refreshToken: rt })
        } catch {
          /* ignore */
        }
        clearSession()
        setUser(null)
      },
      async reloadUser() {
        const r = await api.get('/me')
        setUser(r.data)
      },
    }),
    [user, ready, stateCode, setStateCode],
  )

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}

export function useAuth() {
  const ctx = useContext(AuthContext)
  if (!ctx) throw new Error('useAuth must be inside AuthProvider')
  return ctx
}
