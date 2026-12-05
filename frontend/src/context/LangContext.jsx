// Hindi / English switch.
//   const { lang, L, pick } = useLang()
//   L('Upload', 'अपलोड करें')          -> text in the current language
//   pick(scheme, 'name')               -> scheme.nameEn or scheme.nameHi from the API
//   pickMsg(error)                     -> error.en or error.hi
import { createContext, useContext, useEffect, useMemo, useState } from 'react'

const LangContext = createContext(null)
const KEY = 'le.lang'

export function LangProvider({ children }) {
  const [lang, setLang] = useState(() => localStorage.getItem(KEY) || 'hi')

  useEffect(() => {
    localStorage.setItem(KEY, lang)
    document.documentElement.lang = lang
  }, [lang])

  const value = useMemo(() => {
    const L = (en, hi) => (lang === 'hi' ? hi ?? en : en)
    const pick = (obj, field) => {
      if (!obj) return ''
      const cap = field.charAt(0).toUpperCase() + field.slice(1)
      const hi = obj[`${field}Hi`] ?? obj[`${cap}Hi`]
      const en = obj[`${field}En`] ?? obj[`${cap}En`]
      return lang === 'hi' ? hi || en || '' : en || hi || ''
    }
    const pickMsg = (m) => (m ? (lang === 'hi' ? m.hi || m.en : m.en || m.hi) : '')
    return { lang, setLang, toggle: () => setLang((l) => (l === 'hi' ? 'en' : 'hi')), L, pick, pickMsg }
  }, [lang])

  return <LangContext.Provider value={value}>{children}</LangContext.Provider>
}

export function useLang() {
  const ctx = useContext(LangContext)
  if (!ctx) throw new Error('useLang must be inside LangProvider')
  return ctx
}
