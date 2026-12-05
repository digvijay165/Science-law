// Which optional services actually work right now (AI, OCR, virus scanner, voice).
// Comes from GET /capabilities, which never contains keys or URLs.
import { createContext, useCallback, useContext, useEffect, useState } from 'react'
import { api } from '../lib/api.js'

const Ctx = createContext(null)

export function CapabilitiesProvider({ children }) {
  const [caps, setCaps] = useState(null)
  const [error, setError] = useState(null)

  const reload = useCallback(async () => {
    try {
      const r = await api.get('/capabilities')
      setCaps(r.data)
      setError(null)
    } catch (e) {
      setError(e)
    }
  }, [])

  useEffect(() => {
    reload()
  }, [reload])

  return <Ctx.Provider value={{ caps, error, reload }}>{children}</Ctx.Provider>
}

export function useCapabilities() {
  return useContext(Ctx)
}
