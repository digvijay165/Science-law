import { useEffect, useState } from 'react'
import { BadgeCheck, Building2, MapPin, Phone } from 'lucide-react'
import { useAuth } from '../../context/AuthContext.jsx'
import { useLang } from '../../context/LangContext.jsx'
import { api } from '../../lib/api.js'
import { Disclaimer, EmptyState, ErrorBox, PageHeader, Select, Spinner } from '../../components/ui.jsx'
import { StatusBadge } from '../../components/StatusBadge.jsx'

export default function Directory() {
  const { L, pick } = useLang()
  const { stateCode } = useAuth()
  const state = stateCode || 'RJ'
  const [kind, setKind] = useState('')
  const [districtId, setDistrictId] = useState('')
  const [districts, setDistricts] = useState([])
  const [res, setRes] = useState(null)
  const [error, setError] = useState(null)

  useEffect(() => {
    api.get(`/states/${state}/districts`).then((r) => setDistricts(r.data)).catch(() => {})
  }, [state])
  useEffect(() => {
    setError(null)
    setRes(null)
    api.get('/directory', { state, kind: kind || undefined, districtId: districtId || undefined }).then(setRes).catch(setError)
  }, [state, kind, districtId])

  const dname = (id) => pick(districts.find((d) => d.id === id), 'name')
  return (
    <div>
      <PageHeader icon={Building2} title={L('Notary & stamp vendor directory', 'नोटरी व स्टाम्प विक्रेता निर्देशिका')}
        subtitle={L('Only listings checked by an administrator are shown.', 'केवल एडमिन द्वारा जांचे गए नाम दिखाए जाते हैं।')} />
      <div className="mb-4 grid gap-3 sm:grid-cols-2 lg:max-w-2xl">
        <Select aria-label={L('Type', 'प्रकार')} value={kind} onChange={(e) => setKind(e.target.value)} placeholder={L('Notaries and stamp vendors', 'नोटरी और स्टाम्प विक्रेता')}
          options={[{ value: 'notary', label: L('Notaries', 'नोटरी') }, { value: 'stamp_vendor', label: L('Stamp vendors', 'स्टाम्प विक्रेता') }]} />
        <Select aria-label={L('District', 'ज़िला')} value={districtId} onChange={(e) => setDistrictId(e.target.value)} placeholder={L('All districts', 'सभी ज़िले')}
          options={districts.map((d) => ({ value: d.id, label: pick(d, 'name') }))} />
      </div>
      <ErrorBox error={error} />
      {!res && !error && <Spinner />}
      {res?.data.length === 0 && <EmptyState title={L('No verified listings here yet', 'यहाँ अभी कोई सत्यापित नाम नहीं')} />}
      <ul className="grid gap-3 md:grid-cols-2">
        {res?.data.map((l) => (
          <li key={l.id} className="rounded-xl border border-slate-200 bg-white p-4">
            <div className="flex items-start justify-between gap-2">
              <div>
                <p className="text-xs font-semibold uppercase text-slate-500">{l.kind === 'notary' ? L('Notary', 'नोटरी') : L('Stamp vendor', 'स्टाम्प विक्रेता')}</p>
                <h2 className="font-semibold text-slate-900">{l.name}</h2>
              </div>
              {l.verificationStatus === 'verified' ? <BadgeCheck className="size-6 text-green-700" aria-label={L('Verified', 'सत्यापित')} /> : <StatusBadge status={l.verificationStatus} />}
            </div>
            <p className="mt-2 flex items-start gap-2 text-sm text-slate-700"><MapPin className="mt-0.5 size-4 shrink-0" aria-hidden /> {l.address}{l.districtId && `, ${dname(l.districtId)}`}</p>
            <p className="mt-1 text-xs text-slate-500">{L('Licence', 'लाइसेंस')}: {l.licenceNo} · {l.licenceAuthority}</p>
            <p className="text-xs text-slate-500">{L('Languages', 'भाषाएं')}: {l.languages}</p>
            {l.phone && (
              <a href={`tel:${l.phone}`} className="mt-3 inline-flex min-h-10 items-center gap-2 rounded-lg border border-slate-300 px-3 text-sm font-semibold hover:bg-slate-50">
                <Phone className="size-4" aria-hidden /> {l.phone}
              </a>
            )}
          </li>
        ))}
      </ul>
      <Disclaimer meta={res?.meta} />
    </div>
  )
}
