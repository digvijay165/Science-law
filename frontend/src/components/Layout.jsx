import { useEffect, useState } from 'react'
import { Link, NavLink, Outlet, useLocation, useNavigate } from 'react-router-dom'
import { Languages, Lock, LogIn, LogOut, MapPin, Menu, PhoneCall, ShieldCheck, X } from 'lucide-react'
import { useAuth } from '../context/AuthContext.jsx'
import { useLang } from '../context/LangContext.jsx'
import { useCapabilities } from '../context/CapabilitiesContext.jsx'
import { NAV } from '../lib/nav.js'
import { Alert, cx } from './ui.jsx'
import { DEMO_MODE, here } from '../lib/site.js'

const ROLE = { user: ['Citizen', 'नागरिक'], admin: ['Admin', 'एडमिन'], notary: ['Notary', 'नोटरी'], vendor: ['Stamp vendor', 'स्टाम्प विक्रेता'] }

function SideNav({ onNavigate }) {
  const { L } = useLang()
  const { user } = useAuth()
  return (
    <nav aria-label={L('Main menu', 'मुख्य मेनू')} className="space-y-5">
      {NAV.map((group) => {
        const items = group.items.filter((i) => !i.roles || (user && i.roles.includes(user.role)))
        if (!items.length) return null
        return (
          <div key={group.en}>
            <p className="px-3 text-xs font-bold uppercase tracking-wide text-slate-500">{L(group.en, group.hi)}</p>
            <ul className="mt-1 space-y-0.5">
              {items.map((it) => (
                <li key={it.to}>
                  <NavLink
                    to={it.to}
                    end={it.to === '/cyber'}
                    onClick={onNavigate}
                    className={({ isActive }) =>
                      cx(
                        'flex min-h-10 items-center gap-3 rounded-lg px-3 py-2 text-sm font-medium',
                        isActive ? 'bg-brand-100 text-brand-800' : 'text-slate-700 hover:bg-slate-100',
                      )
                    }
                  >
                    <it.icon className="size-5 shrink-0" aria-hidden />
                    <span className="flex-1">{L(it.en, it.hi)}</span>
                    {it.auth && !user && <Lock className="size-3.5 text-slate-400" aria-label={L('sign-in needed', 'लॉग इन ज़रूरी')} />}
                  </NavLink>
                </li>
              ))}
            </ul>
          </div>
        )
      })}
    </nav>
  )
}

export default function Layout() {
  const { L, lang, toggle } = useLang()
  const { user, logout, stateCode } = useAuth()
  const { error: capsError } = useCapabilities()
  const [open, setOpen] = useState(false)
  const nav = useNavigate()
  const loc = useLocation()

  useEffect(() => setOpen(false), [loc.pathname])

  return (
    <div className="min-h-dvh">
      <a href="#main" className="sr-only focus:not-sr-only focus:absolute focus:z-50 focus:bg-white focus:p-2">
        {L('Skip to content', 'सामग्री पर जाएं')}
      </a>
      <header className="no-print sticky top-0 z-30 border-b border-slate-200 bg-white/95 backdrop-blur">
        <div className="mx-auto flex h-16 max-w-7xl items-center gap-2 px-3 sm:px-5">
          <button className="rounded-lg p-2 lg:hidden" onClick={() => setOpen(true)} aria-label={L('Open menu', 'मेनू खोलें')}>
            <Menu className="size-6" />
          </button>
          <Link to="/" className="flex items-center gap-2 font-bold text-slate-900">
            <ShieldCheck className="size-7 text-brand-600" aria-hidden />
            <span className="text-lg">LegalEase AI</span>
          </Link>
          <div className="ml-auto flex items-center gap-1 sm:gap-2">
            <Link
              to="/select-state"
              className="hidden items-center gap-1 rounded-lg px-2 py-2 text-sm font-medium text-slate-700 hover:bg-slate-100 sm:flex"
              title={L('Change state', 'राज्य बदलें')}
            >
              <MapPin className="size-4" aria-hidden /> {stateCode || L('Choose state', 'राज्य चुनें')}
            </Link>
            <button
              onClick={toggle}
              className="flex min-h-10 items-center gap-1 rounded-lg border border-slate-300 px-2.5 text-sm font-semibold hover:bg-slate-50"
              aria-label={L('Switch to Hindi', 'अंग्रेज़ी में बदलें')}
            >
              <Languages className="size-4" aria-hidden /> {lang === 'hi' ? 'English' : 'हिन्दी'}
            </button>
            {user ? (
              <div className="flex items-center gap-2">
                <span className="hidden text-right text-xs leading-tight md:block">
                  <span className="block font-semibold text-slate-900">{user.fullName}</span>
                  <span className="text-slate-500">{L(...(ROLE[user.role] || [user.role, user.role]))}</span>
                </span>
                <button
                  onClick={async () => {
                    await logout()
                    nav('/')
                  }}
                  className="flex min-h-10 items-center gap-1 rounded-lg px-2.5 text-sm font-medium text-slate-700 hover:bg-slate-100"
                >
                  <LogOut className="size-4" aria-hidden /> <span className="hidden sm:inline">{L('Sign out', 'लॉग आउट')}</span>
                </button>
              </div>
            ) : (
              <Link to="/login" className="flex min-h-10 items-center gap-1 rounded-lg bg-brand-600 px-3 text-sm font-semibold text-white hover:bg-brand-700">
                <LogIn className="size-4" aria-hidden /> {L('Sign in', 'लॉग इन')}
              </Link>
            )}
          </div>
        </div>
      </header>

      {/* mobile drawer */}
      {open && (
        <div className="fixed inset-0 z-40 lg:hidden" role="dialog" aria-modal="true">
          <div className="absolute inset-0 bg-slate-900/40" onClick={() => setOpen(false)} />
          <div className="absolute inset-y-0 left-0 w-80 max-w-[85%] overflow-y-auto bg-white p-4 shadow-xl">
            <div className="mb-4 flex items-center justify-between">
              <span className="font-bold">{L('Menu', 'मेनू')}</span>
              <button onClick={() => setOpen(false)} className="rounded-lg p-2" aria-label={L('Close menu', 'मेनू बंद करें')}>
                <X className="size-6" />
              </button>
            </div>
            <Link to="/select-state" className="mb-4 flex items-center gap-2 rounded-lg bg-slate-100 px-3 py-2 text-sm">
              <MapPin className="size-4" /> {L('State', 'राज्य')}: {stateCode || L('choose', 'चुनें')}
            </Link>
            <SideNav onNavigate={() => setOpen(false)} />
          </div>
        </div>
      )}

      <div className="mx-auto flex max-w-7xl gap-6 px-3 sm:px-5">
        <aside className="no-print sticky top-16 hidden h-[calc(100dvh-4rem)] w-64 shrink-0 overflow-y-auto py-5 lg:block">
          <SideNav />
        </aside>
        <main id="main" className="min-w-0 flex-1 py-5 pb-16">
          {DEMO_MODE && (
            <Alert tone="warning" className="mb-4" title={L('Exhibition demo', 'प्रदर्शनी डेमो')}>
              {L('This online copy is for demonstration only. All accounts and files are deleted regularly. Do not upload real documents or personal information.', 'यह ऑनलाइन कॉपी केवल प्रदर्शन के लिए है। सभी खाते और फ़ाइलें नियमित रूप से हटा दी जाती हैं। असली दस्तावेज़ या निजी जानकारी अपलोड न करें।')}
            </Alert>
          )}
          {capsError?.code === 'network' && (
            <Alert tone="danger" className="mb-4" title={here(L, ['The LegalEase server is not running', 'LegalEase सर्वर नहीं चल रहा'], ['The LegalEase server is not responding', 'LegalEase सर्वर जवाब नहीं दे रहा'])}>
              {here(L,
                ['Start the backend (go run ./cmd/api) and reload this page.', 'बैकएंड शुरू करें (go run ./cmd/api) और पेज दोबारा लोड करें।'],
                ['It may be waking up after a quiet period, which can take about a minute. Reload this page shortly.', 'कुछ देर बंद रहने के बाद यह चालू हो रहा हो सकता है, इसमें लगभग एक मिनट लगता है। थोड़ी देर में पेज दोबारा लोड करें।'])}
            </Alert>
          )}
          <Outlet />
        </main>
      </div>

      <footer className="no-print border-t border-slate-200 bg-white">
        <div className="mx-auto flex max-w-7xl flex-wrap items-center justify-between gap-2 px-5 py-4 text-xs text-slate-600">
          <span>
            {here(L,
              ['Runs on this computer. Your files stay in local, encrypted storage. Not a government website. Drafts are not legally valid until properly signed and notarised.',
                'यह इसी कंप्यूटर पर चलता है। आपकी फ़ाइलें स्थानीय, एन्क्रिप्टेड स्टोरेज में रहती हैं। यह सरकारी वेबसाइट नहीं है। मसौदे सही हस्ताक्षर और नोटरी के बिना मान्य नहीं हैं।'],
              ['Files you upload are stored encrypted on the LegalEase server. Not a government website. Drafts are not legally valid until properly signed and notarised.',
                'आपकी अपलोड की गई फ़ाइलें LegalEase सर्वर पर एन्क्रिप्ट करके रखी जाती हैं। यह सरकारी वेबसाइट नहीं है। मसौदे सही हस्ताक्षर और नोटरी के बिना मान्य नहीं हैं।'],
            )}
          </span>
          <a href="tel:1930" className="flex items-center gap-1 font-semibold text-red-700">
            <PhoneCall className="size-4" aria-hidden /> {L('Cyber fraud helpline: 1930', 'साइबर ठगी हेल्पलाइन: 1930')}
          </a>
        </div>
      </footer>
    </div>
  )
}
