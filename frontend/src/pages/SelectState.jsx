import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { CheckCircle2, MapPin } from 'lucide-react'
import { useAuth } from '../context/AuthContext.jsx'
import { useLang } from '../context/LangContext.jsx'
import { api } from '../lib/api.js'
import { ErrorBox, PageHeader, Spinner, cx } from '../components/ui.jsx'

export default function SelectState() {
  const { L, pick } = useLang()
  const { stateCode, setStateCode, user } = useAuth()
  const nav = useNavigate()
  const [states, setStates] = useState(null)
  const [districts, setDistricts] = useState([])
  const [error, setError] = useState(null)

  useEffect(() => {
    api.get('/states').then((r) => setStates(r.data)).catch(setError)
  }, [])
  useEffect(() => {
    if (stateCode) api.get(`/states/${stateCode}/districts`).then((r) => setDistricts(r.data)).catch(() => setDistricts([]))
  }, [stateCode])

  return (
    <div>
      <PageHeader icon={MapPin} title={L('Choose your state', 'अपना राज्य चुनें')}
        subtitle={L('Certificates and schemes are shown for this state. Rajasthan is available first; more states will be added.', 'प्रमाण पत्र और योजनाएं इसी राज्य के लिए दिखेंगी। पहले राजस्थान उपलब्ध है; और राज्य जोड़े जाएंगे।')} />
      <ErrorBox error={error} />
      {!states && !error && <Spinner />}
      <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
        {states?.map((s) => (
          <button key={s.code} disabled={!s.isActive}
            onClick={async () => {
              await setStateCode(s.code)
              nav(user ? '/dashboard' : '/certificates')
            }}
            className={cx('flex items-center justify-between rounded-xl border-2 bg-white p-4 text-left',
              stateCode === s.code ? 'border-brand-600' : 'border-slate-200 hover:border-brand-600', !s.isActive && 'opacity-50')}>
            <span>
              <span className="block text-lg font-semibold">{pick(s, 'name')}</span>
              <span className="text-sm text-slate-500">{s.isActive ? s.code : L('Coming soon', 'जल्द आ रहा है')}</span>
            </span>
            {stateCode === s.code && <CheckCircle2 className="size-6 text-brand-600" aria-label={L('selected', 'चुना गया')} />}
          </button>
        ))}
      </div>
      {districts.length > 0 && (
        <p className="mt-6 text-sm text-slate-600">
          {L('Districts covered: ', 'शामिल ज़िले: ')}
          {districts.map((d) => pick(d, 'name')).join(', ')}
        </p>
      )}
    </div>
  )
}
