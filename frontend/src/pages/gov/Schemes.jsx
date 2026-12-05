import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { CheckCircle2, CircleHelp, Gauge, ListChecks, Search, XCircle } from 'lucide-react'
import { useAuth } from '../../context/AuthContext.jsx'
import { useLang } from '../../context/LangContext.jsx'
import { api } from '../../lib/api.js'
import { rules, validate } from '../../lib/validate.js'
import { Alert, Button, Card, Disclaimer, EmptyState, ErrorBox, Field, Input, PageHeader, Select, Spinner, Tabs } from '../../components/ui.jsx'
import { StatusBadge } from '../../components/StatusBadge.jsx'

const CAT = {
  farmer: ['Farmers', 'किसान'], scholarship: ['Scholarships', 'छात्रवृत्ति'], child_welfare: ['Child welfare', 'बाल कल्याण'],
  pension: ['Pension', 'पेंशन'], health: ['Health', 'स्वास्थ्य'], housing: ['Housing', 'आवास'], women: ['Women', 'महिला'],
}

function SchemeCard({ s, children }) {
  const { L, pick } = useLang()
  return (
    <div className="rounded-xl border border-slate-200 bg-white p-4">
      <div className="flex flex-wrap items-start justify-between gap-2">
        <Link to={`/schemes/${s.slug}`} className="font-semibold text-slate-900 underline-offset-2 hover:underline">{pick(s, 'name')}</Link>
        <StatusBadge status={s.freshness || s.verificationStatus} />
      </div>
      <p className="text-xs text-slate-500">{pick(s, 'department')} · {s.stateCode ? s.stateCode : L('Central scheme', 'केंद्रीय योजना')}</p>
      <p className="mt-2 text-sm text-slate-700">{pick(s, 'benefit')}</p>
      {children}
    </div>
  )
}

function Browse({ state }) {
  const { L } = useLang()
  const [q, setQ] = useState('')
  const [category, setCategory] = useState('')
  const [verifiedOnly, setVerifiedOnly] = useState(false)
  const [cats, setCats] = useState([])
  const [res, setRes] = useState(null)
  const [error, setError] = useState(null)

  useEffect(() => {
    api.get('/schemes/categories').then((r) => setCats(r.data)).catch(() => {})
  }, [])
  useEffect(() => {
    const t = setTimeout(() => {
      setError(null)
      api.get('/schemes', { state, q: q.trim() || undefined, category: category || undefined, verifiedOnly: verifiedOnly || undefined, pageSize: 50 }).then(setRes).catch(setError)
    }, 250)
    return () => clearTimeout(t)
  }, [q, category, verifiedOnly, state])

  return (
    <div>
      <div className="mb-4 grid gap-3 sm:grid-cols-3">
        <div className="relative sm:col-span-1">
          <Search className="pointer-events-none absolute left-3 top-3 size-5 text-slate-400" aria-hidden />
          <Input className="pl-10" placeholder={L('Search schemes', 'योजनाएं खोजें')} value={q} onChange={(e) => setQ(e.target.value)} aria-label={L('Search schemes', 'योजनाएं खोजें')} />
        </div>
        <Select aria-label={L('Category', 'श्रेणी')} value={category} onChange={(e) => setCategory(e.target.value)} placeholder={L('All categories', 'सभी श्रेणियां')}
          options={cats.map((c) => ({ value: c, label: CAT[c] ? L(...CAT[c]) : c }))} />
        <label className="flex min-h-11 items-center gap-2 text-sm">
          <input type="checkbox" className="size-5" checked={verifiedOnly} onChange={(e) => setVerifiedOnly(e.target.checked)} />
          {L('Only verified information', 'केवल सत्यापित जानकारी')}
        </label>
      </div>
      <ErrorBox error={error} />
      {!res && !error && <Spinner />}
      {res && res.data.items.length === 0 && <EmptyState title={L('No schemes match', 'कोई योजना नहीं मिली')} />}
      <div className="grid gap-3 md:grid-cols-2">{res?.data.items.map((s) => <SchemeCard key={s.id} s={s} />)}</div>
      <Disclaimer meta={res?.meta} />
    </div>
  )
}

const RESULT_ICON = { pass: [CheckCircle2, 'text-green-700'], fail: [XCircle, 'text-red-700'], unknown: [CircleHelp, 'text-slate-500'] }

function Eligibility({ state }) {
  const { L, pickMsg } = useLang()
  const [p, setP] = useState({ age: '', annualIncome: '', gender: '', category: '', educationLevel: '', occupation: '', hasDisability: '', isBpl: '', marksPercent: '' })
  const [errors, setErrors] = useState({})
  const [res, setRes] = useState(null)
  const [error, setError] = useState(null)
  const [busy, setBusy] = useState(false)
  const set = (k) => (e) => setP({ ...p, [k]: e.target.value })

  const submit = async (e) => {
    e.preventDefault()
    const errs = validate({ age: [rules.number(0, 120)], annualIncome: [rules.number(0, 1e10)], marksPercent: [rules.number(0, 100)] }, p)
    setErrors(errs)
    if (Object.keys(errs).length) return
    const body = { stateCode: state }
    for (const k of ['age', 'annualIncome', 'marksPercent']) if (p[k] !== '') body[k] = Number(p[k])
    for (const k of ['gender', 'category', 'educationLevel', 'occupation']) if (p[k]) body[k] = p[k]
    for (const k of ['hasDisability', 'isBpl']) if (p[k]) body[k] = p[k] === 'yes'
    setBusy(true)
    setError(null)
    try {
      setRes(await api.post('/schemes/match', body))
    } catch (err) {
      setError(err)
    } finally {
      setBusy(false)
    }
  }
  const yesNo = [{ value: 'yes', label: L('Yes', 'हाँ') }, { value: 'no', label: L('No', 'नहीं') }]
  const ask = L('Prefer not to say', 'नहीं बताना')
  const msg = (k) => errors[k] && L(...errors[k])

  const order = { potentially_eligible: 0, check_with_department: 1, not_eligible: 2 }
  return (
    <div className="grid gap-5 lg:grid-cols-5">
      <Card className="lg:col-span-2">
        <h2 className="font-bold">{L('About you', 'आपके बारे में')}</h2>
        <p className="mt-1 text-xs text-slate-500">{L('All fields are optional. Nothing here is saved.', 'सभी जानकारी वैकल्पिक है। यहाँ कुछ भी सेव नहीं होता।')}</p>
        <form onSubmit={submit} className="mt-3 grid grid-cols-2 gap-3" noValidate>
          <Field label={L('Age', 'आयु')} error={msg('age')}>{(id) => <Input id={id} inputMode="numeric" value={p.age} onChange={set('age')} />}</Field>
          <Field label={L('Family income / year (₹)', 'पारिवारिक आय / वर्ष (₹)')} error={msg('annualIncome')}>{(id) => <Input id={id} inputMode="numeric" value={p.annualIncome} onChange={set('annualIncome')} />}</Field>
          <Field label={L('Gender', 'लिंग')}>{(id) => <Select id={id} value={p.gender} onChange={set('gender')} placeholder={ask} options={[{ value: 'female', label: L('Female', 'महिला') }, { value: 'male', label: L('Male', 'पुरुष') }, { value: 'transgender', label: L('Transgender', 'ट्रांसजेंडर') }]} />}</Field>
          <Field label={L('Category', 'वर्ग')}>{(id) => <Select id={id} value={p.category} onChange={set('category')} placeholder={ask} options={['general', 'obc', 'mbc', 'sc', 'st', 'ews'].map((v) => ({ value: v, label: v.toUpperCase() }))} />}</Field>
          <Field label={L('Education', 'शिक्षा')}>{(id) => <Select id={id} value={p.educationLevel} onChange={set('educationLevel')} placeholder={ask} options={[
            ['none', 'None', 'कोई नहीं'], ['primary', 'Primary', 'प्राथमिक'], ['secondary', 'Class 10', 'कक्षा 10'], ['higher_secondary', 'Class 12', 'कक्षा 12'],
            ['diploma', 'Diploma', 'डिप्लोमा'], ['ug', 'Graduation', 'स्नातक'], ['pg', 'Post-graduation', 'स्नातकोत्तर'], ['phd', 'PhD', 'पीएचडी']].map(([v, en, hi]) => ({ value: v, label: L(en, hi) }))} />}</Field>
          <Field label={L('Occupation', 'व्यवसाय')}>{(id) => <Select id={id} value={p.occupation} onChange={set('occupation')} placeholder={ask} options={[
            ['student', 'Student', 'विद्यार्थी'], ['farmer', 'Farmer', 'किसान'], ['worker', 'Worker', 'श्रमिक'], ['unemployed', 'Unemployed', 'बेरोज़गार'],
            ['self_employed', 'Self-employed', 'स्वरोज़गार'], ['salaried', 'Salaried', 'वेतनभोगी']].map(([v, en, hi]) => ({ value: v, label: L(en, hi) }))} />}</Field>
          <Field label={L('Disability', 'दिव्यांगता')}>{(id) => <Select id={id} value={p.hasDisability} onChange={set('hasDisability')} placeholder={ask} options={yesNo} />}</Field>
          <Field label={L('BPL card', 'BPL कार्ड')}>{(id) => <Select id={id} value={p.isBpl} onChange={set('isBpl')} placeholder={ask} options={yesNo} />}</Field>
          <Field label={L('Last exam marks %', 'पिछली परीक्षा अंक %')} error={msg('marksPercent')}>{(id) => <Input id={id} inputMode="decimal" value={p.marksPercent} onChange={set('marksPercent')} />}</Field>
          <div className="col-span-2"><Button type="submit" loading={busy} icon={ListChecks} className="w-full">{L('Check schemes', 'योजनाएं जांचें')}</Button></div>
        </form>
      </Card>
      <div className="space-y-3 lg:col-span-3">
        <ErrorBox error={error} />
        {!res && !error && (
          <Alert tone="info" title={L('How this works', 'यह कैसे काम करता है')}>
            {L('We compare your answers with the rules recorded for each scheme. The department makes the final decision – we never guarantee eligibility.',
              'हम आपके जवाबों की तुलना हर योजना के दर्ज नियमों से करते हैं। अंतिम निर्णय विभाग का है – हम पात्रता की गारंटी नहीं देते।')}
          </Alert>
        )}
        {res?.data.results.length === 0 && <EmptyState title={L('No schemes recorded for this state yet', 'इस राज्य के लिए अभी कोई योजना दर्ज नहीं')} />}
        {res?.data.results
          .slice()
          .sort((a, b) => order[a.evaluation.status] - order[b.evaluation.status])
          .map(({ scheme, evaluation }) => (
            <SchemeCard key={scheme.id} s={scheme}>
              <div className="mt-3 flex items-center gap-2">
                <span className="text-sm font-medium">{L('Result', 'परिणाम')}:</span>
                <StatusBadge status={evaluation.status} size="lg" />
              </div>
              <ul className="mt-2 space-y-1">
                {evaluation.criteria?.map((c, i) => {
                  const [Icon, cls] = RESULT_ICON[c.result] || RESULT_ICON.unknown
                  return (
                    <li key={i} className="flex gap-2 text-sm">
                      <Icon className={`mt-0.5 size-4 shrink-0 ${cls}`} aria-label={c.result} /> {pickMsg(c)}
                    </li>
                  )
                })}
              </ul>
            </SchemeCard>
          ))}
        <Disclaimer meta={res?.meta} />
      </div>
    </div>
  )
}

export default function Schemes() {
  const { L } = useLang()
  const { stateCode } = useAuth()
  const [tab, setTab] = useState('eligibility')
  return (
    <div>
      <PageHeader icon={Gauge} title={L('Government schemes & eligibility', 'सरकारी योजनाएं व पात्रता')}
        subtitle={L('Answer a few questions to see which schemes you may qualify for, and what documents you need.', 'कुछ सवालों के जवाब दें और देखें कि आप किन योजनाओं के पात्र हो सकते हैं और कौन से दस्तावेज़ चाहिए।')} />
      <Tabs value={tab} onChange={setTab} tabs={[
        { value: 'eligibility', label: L('Check eligibility', 'पात्रता जांचें'), icon: ListChecks },
        { value: 'browse', label: L('Browse all schemes', 'सभी योजनाएं देखें'), icon: Search },
      ]} />
      {tab === 'browse' ? <Browse state={stateCode || 'RJ'} /> : <Eligibility state={stateCode || 'RJ'} />}
    </div>
  )
}
