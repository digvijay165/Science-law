// Admins confirm that certificate/scheme information still matches the official source,
// and approve or reject notary / stamp vendor listings. Only verified listings are public.
import { useEffect, useState } from 'react'
import { Check, X } from 'lucide-react'
import { useLang } from '../../context/LangContext.jsx'
import { api } from '../../lib/api.js'
import { fmtDate } from '../../lib/format.js'
import { Button, Card, EmptyState, ErrorBox, ExternalLink, Spinner } from '../../components/ui.jsx'
import { StatusBadge } from '../../components/StatusBadge.jsx'

export default function VerifyQueue() {
  const { L, pick, lang } = useLang()
  const [listings, setListings] = useState(null)
  const [certs, setCerts] = useState(null)
  const [schemes, setSchemes] = useState(null)
  const [error, setError] = useState(null)
  const [busy, setBusy] = useState('')

  const load = async () => {
    setError(null)
    try {
      const [d, c, s] = await Promise.all([api.get('/admin/directory', { limit: 100 }), api.get('/certificates'), api.get('/schemes')])
      setListings(d.data)
      setCerts(c.data)
      setSchemes(s.data.items)
    } catch (e) {
      setError(e)
    }
  }
  useEffect(() => { load() }, [])
  const act = async (key, fn) => {
    setBusy(key)
    setError(null)
    try {
      await fn()
      await load()
    } catch (e) {
      setError(e)
    } finally {
      setBusy('')
    }
  }
  const checkedQ = L('Confirm you compared this with the official website today?', 'क्या आपने आज इसे आधिकारिक वेबसाइट से मिला लिया है?')

  const pending = listings?.filter((l) => l.verificationStatus !== 'verified') || []
  const ordered = [...pending, ...(listings || []).filter((l) => l.verificationStatus === 'verified')]
  return (
    <div className="space-y-5">
      <ErrorBox error={error} onRetry={load} />
      <Card>
        <h2 className="font-bold">{L('Notary & stamp vendor listings', 'नोटरी व स्टाम्प विक्रेता लिस्टिंग')}</h2>
        <p className="text-sm text-slate-600">{L('Check the licence number with the issuing authority before approving. Only approved listings are shown to citizens.', 'स्वीकृति से पहले जारी करने वाले प्राधिकरण से लाइसेंस संख्या जांचें। नागरिकों को केवल स्वीकृत लिस्टिंग दिखती हैं।')}</p>
        {!listings && !error && <Spinner />}
        {listings && pending.length === 0 && <EmptyState title={L('Nothing waiting for review', 'समीक्षा के लिए कुछ नहीं')} />}
        <ul className="mt-3 space-y-3">
          {ordered.map((l) => (
            <li key={l.id} className="rounded-lg border border-slate-200 p-3 text-sm">
              <div className="flex flex-wrap items-start justify-between gap-2">
                <div>
                  <p className="font-semibold">{l.name} <span className="text-xs font-normal text-slate-500">({l.kind === 'notary' ? L('Notary', 'नोटरी') : L('Stamp vendor', 'स्टाम्प विक्रेता')})</span></p>
                  <p className="text-slate-600">{l.address}</p>
                  <p className="text-slate-600">{L('Licence', 'लाइसेंस')}: {l.licenceNo || '—'} · {l.licenceAuthority || '—'} · {l.phone}</p>
                </div>
                <StatusBadge status={l.verificationStatus} />
              </div>
              <div className="mt-2 flex flex-wrap gap-2">
                {l.verificationStatus !== 'verified' && (
                  <Button icon={Check} loading={busy === l.id + 'v'} onClick={() => act(l.id + 'v', () => api.post(`/admin/directory/${l.id}/verify`, { status: 'verified' }))}>{L('Approve', 'स्वीकृत करें')}</Button>
                )}
                {l.verificationStatus !== 'rejected' && (
                  <Button variant="danger" icon={X} loading={busy === l.id + 'r'} onClick={() => act(l.id + 'r', () => api.post(`/admin/directory/${l.id}/verify`, { status: 'rejected' }))}>
                    {l.verificationStatus === 'verified' ? L('Withdraw approval', 'स्वीकृति वापस लें') : L('Reject', 'अस्वीकार करें')}
                  </Button>
                )}
              </div>
            </li>
          ))}
        </ul>
      </Card>
      <div className="grid gap-5 lg:grid-cols-2">
        {[[L('Certificates', 'प्रमाण पत्र'), certs, 'certificates'], [L('Schemes', 'योजनाएं'), schemes, 'schemes']].map(([title, items, path]) => (
          <Card key={path}>
            <h2 className="font-bold">{title}</h2>
            {!items ? (!error && <Spinner />) : (
              <ul className="mt-2 divide-y divide-slate-100">
                {items.map((x) => (
                  <li key={x.id} className="flex flex-wrap items-center justify-between gap-2 py-2 text-sm">
                    <div>
                      <p className="font-medium">{pick(x, 'name')}</p>
                      <p className="text-xs text-slate-500">{L('Last checked', 'पिछली जांच')}: {fmtDate(x.lastVerifiedOn, lang)}{x.officialUrl && <> · <ExternalLink href={x.officialUrl}>{L('official site', 'आधिकारिक साइट')}</ExternalLink></>}</p>
                    </div>
                    <div className="flex items-center gap-2">
                      <StatusBadge status={x.freshness || x.verificationStatus} />
                      <Button variant="secondary" loading={busy === x.id} onClick={() => confirm(checkedQ) && act(x.id, () => api.post(`/admin/${path}/${x.id}/verify`))}>{L('Mark checked today', 'आज जांचा गया')}</Button>
                    </div>
                  </li>
                ))}
              </ul>
            )}
          </Card>
        ))}
      </div>
    </div>
  )
}
