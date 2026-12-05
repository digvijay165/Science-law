import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { Landmark, Search } from 'lucide-react'
import { useAuth } from '../../context/AuthContext.jsx'
import { useLang } from '../../context/LangContext.jsx'
import { api } from '../../lib/api.js'
import { Disclaimer, EmptyState, ErrorBox, Input, PageHeader, Spinner } from '../../components/ui.jsx'
import { StatusBadge } from '../../components/StatusBadge.jsx'

export default function Certificates() {
  const { L, pick } = useLang()
  const { stateCode } = useAuth()
  const state = stateCode || 'RJ'
  const [q, setQ] = useState('')
  const [res, setRes] = useState(null)
  const [error, setError] = useState(null)

  useEffect(() => {
    const t = setTimeout(() => {
      setError(null)
      api.get('/certificates', { state, q: q.trim() || undefined }).then(setRes).catch(setError)
    }, 250)
    return () => clearTimeout(t)
  }, [q, state])

  return (
    <div>
      <PageHeader icon={Landmark} title={L('Government certificate finder', 'सरकारी प्रमाण पत्र खोजें')}
        subtitle={L('What you need, the steps, and the official place to apply.', 'क्या चाहिए, कौन से चरण, और आधिकारिक आवेदन स्थान।')} />
      <div className="relative mb-4 max-w-lg">
        <Search className="pointer-events-none absolute left-3 top-3 size-5 text-slate-400" aria-hidden />
        <Input className="pl-10" placeholder={L('Search, e.g. income', 'खोजें, जैसे आय')} value={q} onChange={(e) => setQ(e.target.value)}
          aria-label={L('Search certificates', 'प्रमाण पत्र खोजें')} />
      </div>
      <ErrorBox error={error} />
      {!res && !error && <Spinner />}
      {res && res.data.length === 0 && <EmptyState title={L('No certificates found', 'कोई प्रमाण पत्र नहीं मिला')} />}
      <ul className="grid gap-3 md:grid-cols-2">
        {res?.data.map((c) => (
          <li key={c.id}>
            <Link to={`/certificates/${c.slug}`} className="block h-full rounded-xl border border-slate-200 bg-white p-4 hover:border-brand-600">
              <div className="flex items-start justify-between gap-2">
                <h2 className="font-semibold text-slate-900">{pick(c, 'name')}</h2>
                <StatusBadge status={c.verificationStatus} />
              </div>
              <p className="mt-1 text-sm text-slate-600">{pick(c, 'description')}</p>
              <p className="mt-2 text-xs text-slate-500">{L('Fee', 'शुल्क')}: {pick(c, 'fee')}</p>
            </Link>
          </li>
        ))}
      </ul>
      <Disclaimer meta={res?.meta} />
    </div>
  )
}
