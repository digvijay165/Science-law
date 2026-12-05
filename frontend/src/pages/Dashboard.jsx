import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { Bell, CalendarClock, ClipboardList, Fingerprint, LayoutDashboard, Lock, Shield, ShieldCheck, Users } from 'lucide-react'
import { useAuth } from '../context/AuthContext.jsx'
import { useLang } from '../context/LangContext.jsx'
import { useCapabilities } from '../context/CapabilitiesContext.jsx'
import { api } from '../lib/api.js'
import { daysUntil, fmtDate, fmtDateTime } from '../lib/format.js'
import { Card, EmptyState, ErrorBox, PageHeader, Spinner } from '../components/ui.jsx'
import { StatusBadge } from '../components/StatusBadge.jsx'
import { here } from '../lib/site.js'

export default function Dashboard() {
  const { L, lang } = useLang()
  const { user, stateCode } = useAuth()
  const { caps } = useCapabilities()
  const [d, setD] = useState(null)
  const [error, setError] = useState(null)

  const load = async () => {
    setError(null)
    try {
      const [alerts, reminders, apps, docs, monitors] = await Promise.all([
        api.get('/alerts'), api.get('/reminders'), api.get('/applications'), api.get('/documents'), api.get('/doctrace/monitors'),
      ])
      setD({ alerts: alerts.data, reminders: reminders.data, apps: apps.data, docs: docs.data, monitors: monitors.data })
    } catch (e) {
      setError(e)
    }
  }
  useEffect(() => {
    load()
  }, [])

  const markRead = async (id) => {
    await api.post(`/alerts/${id}/read`)
    load()
  }

  const stats = d && [
    { to: '/locker', icon: Lock, n: d.docs.length, en: 'Documents in locker', hi: 'लॉकर में दस्तावेज़' },
    { to: '/applications', icon: ClipboardList, n: d.apps.filter((a) => !['approved', 'rejected', 'closed'].includes(a.status)).length, en: 'Open applications', hi: 'खुले आवेदन' },
    { to: '/doctrace', icon: Fingerprint, n: d.monitors.length, en: 'Documents monitored', hi: 'निगरानी में दस्तावेज़' },
    { to: '/dashboard', icon: Bell, n: d.alerts.filter((a) => !a.readAt).length, en: 'Unread alerts', hi: 'अपठित सूचनाएं' },
  ]

  return (
    <div>
      <PageHeader icon={LayoutDashboard} title={L(`Namaste, ${user.fullName}`, `नमस्ते, ${user.fullName}`)}
        subtitle={L(`State: ${stateCode || user.stateCode}. Here is what needs your attention.`, `राज्य: ${stateCode || user.stateCode}। यह रहा जो आपके ध्यान के लिए है।`)} />

      {user.role !== 'user' && (
        <Link to={{ admin: '/admin', notary: '/notary', vendor: '/vendor' }[user.role]}
          className="mb-4 flex items-center gap-2 rounded-xl border border-brand-600 bg-brand-50 p-4 font-semibold text-brand-800">
          {user.role === 'admin' ? <ShieldCheck className="size-5" /> : <Users className="size-5" />}
          {L('Open your work dashboard', 'अपना कार्य डैशबोर्ड खोलें')} →
        </Link>
      )}

      <ErrorBox error={error} onRetry={load} />
      {!d && !error && <Spinner />}
      {d && (
        <div className="space-y-5">
          <div className="grid grid-cols-2 gap-3 lg:grid-cols-4">
            {stats.map((s) => (
              <Link key={s.en} to={s.to} className="rounded-xl border border-slate-200 bg-white p-4 hover:border-brand-600">
                <s.icon className="size-6 text-brand-600" aria-hidden />
                <p className="mt-2 text-2xl font-bold">{s.n}</p>
                <p className="text-sm text-slate-600">{L(s.en, s.hi)}</p>
              </Link>
            ))}
          </div>

          <div className="grid gap-5 lg:grid-cols-2">
            <Card>
              <h2 className="flex items-center gap-2 font-bold"><Bell className="size-5" /> {L('Alerts', 'सूचनाएं')}</h2>
              {d.alerts.length === 0 ? (
                <p className="mt-2 text-sm text-slate-600">{L('No alerts.', 'कोई सूचना नहीं।')}</p>
              ) : (
                <ul className="mt-2 divide-y divide-slate-100">
                  {d.alerts.slice(0, 8).map((a) => (
                    <li key={a.id} className="flex items-start gap-3 py-2.5">
                      <span className={`mt-1.5 size-2.5 shrink-0 rounded-full ${a.readAt ? 'bg-slate-300' : 'bg-brand-600'}`} aria-hidden />
                      <div className="flex-1">
                        <p className="font-medium">{a.title}</p>
                        <p className="text-sm text-slate-600">{a.body}</p>
                        <p className="text-xs text-slate-400">{fmtDateTime(a.createdAt, lang)}</p>
                        {a.refType === 'doctrace_run' && (
                          <Link to={`/doctrace?run=${a.refId}`} className="text-sm font-semibold text-brand-700 underline">{L('Review', 'देखें')}</Link>
                        )}
                      </div>
                      {!a.readAt && (
                        <button onClick={() => markRead(a.id)} className="text-xs font-semibold text-brand-700 underline">
                          {L('Mark read', 'पढ़ा हुआ')}
                        </button>
                      )}
                    </li>
                  ))}
                </ul>
              )}
            </Card>

            <Card>
              <h2 className="flex items-center gap-2 font-bold"><CalendarClock className="size-5" /> {L('Upcoming reminders', 'आने वाले अनुस्मारक')}</h2>
              {d.reminders.filter((r) => !r.sentAt).length === 0 ? (
                <p className="mt-2 text-sm text-slate-600">{L('Nothing due.', 'कुछ बाकी नहीं।')}</p>
              ) : (
                <ul className="mt-2 divide-y divide-slate-100">
                  {d.reminders.filter((r) => !r.sentAt).slice(0, 8).map((r) => {
                    const days = daysUntil(r.dueAt)
                    return (
                      <li key={r.id} className="flex items-center justify-between gap-2 py-2.5">
                        <span className="text-sm">{r.title}</span>
                        <span className={`shrink-0 text-xs font-semibold ${days <= 3 ? 'text-red-700' : 'text-slate-600'}`}>
                          {fmtDate(r.dueAt, lang)} ({days >= 0 ? L(`in ${days} days`, `${days} दिन में`) : L('overdue', 'समय निकल गया')})
                        </span>
                      </li>
                    )
                  })}
                </ul>
              )}
            </Card>
          </div>

          <Card>
            <h2 className="flex items-center gap-2 font-bold"><Shield className="size-5" /> {here(L, ['Service status on this computer', 'इस कंप्यूटर पर सेवाओं की स्थिति'], ['Service status', 'सेवाओं की स्थिति'])}</h2>
            {caps ? (
              <ul className="mt-3 grid gap-2 text-sm sm:grid-cols-2 lg:grid-cols-3">
                <li className="flex justify-between gap-2">{L('Virus scanner', 'वायरस स्कैनर')} <StatusBadge status={caps.malwareScan} /></li>
                <li className="flex justify-between gap-2">{L('Text reading (OCR)', 'टेक्स्ट पढ़ना (OCR)')} <StatusBadge status={caps.ocr ? 'ok' : 'not_installed'} /></li>
                <li className="flex justify-between gap-2">{L('AI assistant', 'AI सहायक')} <StatusBadge status={caps.ai.text.available ? 'ok' : caps.ai.text.blocked ? 'blocked' : 'not_configured'} /></li>
                <li className="flex justify-between gap-2">{L('Official govt. verification', 'आधिकारिक सरकारी सत्यापन')} <StatusBadge status="not_configured" label={L('Not connected', 'जुड़ा नहीं')} /></li>
              </ul>
            ) : <Spinner />}
          </Card>

          {d.docs.length === 0 && d.apps.length === 0 && (
            <EmptyState icon={Lock} title={L('Get started', 'शुरू करें')}>
              {L('Add a document to your locker or track an application.', 'लॉकर में दस्तावेज़ जोड़ें या आवेदन ट्रैक करें।')}
            </EmptyState>
          )}
        </div>
      )}
    </div>
  )
}
