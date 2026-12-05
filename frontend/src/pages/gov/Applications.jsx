import { useEffect, useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import { CalendarClock, ClipboardList, Plus, Trash2 } from 'lucide-react'
import { useLang } from '../../context/LangContext.jsx'
import { api } from '../../lib/api.js'
import { daysUntil, fmtDate } from '../../lib/format.js'
import { rules, validate } from '../../lib/validate.js'
import { Button, Card, EmptyState, ErrorBox, ExternalLink, Field, Input, PageHeader, Select, Spinner, Textarea } from '../../components/ui.jsx'
import { StatusBadge } from '../../components/StatusBadge.jsx'

const STATUSES = ['draft', 'submitted', 'in_review', 'approved', 'rejected', 'closed']
// The backend update replaces every field, so always send the whole record.
const day = (v) => (v ? String(v).slice(0, 10) : undefined)
const fullRecord = (a, status) => ({
  title: a.title, department: a.department, portalUrl: a.portalUrl || undefined, referenceNo: a.referenceNo, notes: a.notes,
  status, submittedOn: day(a.submittedOn), expectedBy: day(a.expectedBy),
})
const empty = { title: '', department: '', portalUrl: '', referenceNo: '', status: 'submitted', submittedOn: '', expectedBy: '', notes: '' }

export default function Applications() {
  const { L, lang } = useLang()
  const [params, setParams] = useSearchParams()
  const [list, setList] = useState(null)
  const [error, setError] = useState(null)
  const [showForm, setShowForm] = useState(false)
  const [form, setForm] = useState(empty)
  const [errors, setErrors] = useState({})
  const [busy, setBusy] = useState(false)
  const [formError, setFormError] = useState(null)

  const load = () => api.get('/applications').then((r) => setList(r.data)).catch(setError)
  useEffect(() => {
    load()
    if (params.get('new')) {
      setForm({ ...empty, title: params.get('new'), portalUrl: params.get('portal') || '' })
      setShowForm(true)
      setParams({}, { replace: true })
    }
  }, [])

  const set = (k) => (e) => setForm({ ...form, [k]: e.target.value })
  const submit = async (e) => {
    e.preventDefault()
    const errs = validate({ title: [rules.required, rules.min(2), rules.max(200)], portalUrl: [rules.url], referenceNo: [rules.max(80)], notes: [rules.max(2000)] }, form)
    if (form.submittedOn && form.expectedBy && form.expectedBy < form.submittedOn) errs.expectedBy = ['Must be after the submitted date.', 'जमा तिथि के बाद होनी चाहिए।']
    setErrors(errs)
    if (Object.keys(errs).length) return
    const body = Object.fromEntries(Object.entries(form).filter(([, v]) => v !== ''))
    setBusy(true)
    setFormError(null)
    try {
      await api.post('/applications', body)
      setForm(empty)
      setShowForm(false)
      load()
    } catch (err) {
      setFormError(err)
    } finally {
      setBusy(false)
    }
  }
  const msg = (k) => errors[k] && L(...errors[k])
  const statusLabel = (s) => ({ draft: L('Draft', 'मसौदा'), submitted: L('Submitted', 'जमा'), in_review: L('In review', 'जांच में'), approved: L('Approved', 'स्वीकृत'), rejected: L('Rejected', 'अस्वीकृत'), closed: L('Closed', 'बंद') })[s]

  return (
    <div>
      <PageHeader icon={ClipboardList} title={L('Application tracker', 'आवेदन ट्रैकर')}
        subtitle={L('Keep reference numbers and dates in one place. You update the status yourself after checking the official portal.', 'संदर्भ संख्या और तारीखें एक जगह रखें। आधिकारिक पोर्टल पर देखकर स्थिति आप स्वयं अपडेट करें।')}>
        <Button icon={Plus} onClick={() => setShowForm((s) => !s)}>{L('Add application', 'आवेदन जोड़ें')}</Button>
      </PageHeader>
      <p className="mb-4 rounded-lg bg-slate-100 p-3 text-xs text-slate-600">
        {L('LegalEase is not connected to government systems, so it cannot fetch the official status automatically.', 'LegalEase सरकारी सिस्टम से जुड़ा नहीं है, इसलिए आधिकारिक स्थिति अपने आप नहीं ला सकता।')}
      </p>

      {showForm && (
        <Card className="mb-5">
          <form onSubmit={submit} className="grid gap-3 sm:grid-cols-2" noValidate>
            <Field label={L('What did you apply for?', 'किसके लिए आवेदन किया?')} required error={msg('title')}>{(id) => <Input id={id} value={form.title} onChange={set('title')} aria-invalid={!!errors.title} />}</Field>
            <Field label={L('Office / department', 'कार्यालय / विभाग')}>{(id) => <Input id={id} value={form.department} onChange={set('department')} />}</Field>
            <Field label={L('Reference / application number', 'संदर्भ / आवेदन संख्या')} error={msg('referenceNo')}>{(id) => <Input id={id} value={form.referenceNo} onChange={set('referenceNo')} />}</Field>
            <Field label={L('Official portal link', 'आधिकारिक पोर्टल लिंक')} error={msg('portalUrl')}>{(id) => <Input id={id} value={form.portalUrl} onChange={set('portalUrl')} placeholder="https://" aria-invalid={!!errors.portalUrl} />}</Field>
            <Field label={L('Submitted on', 'जमा करने की तिथि')}>{(id) => <Input id={id} type="date" value={form.submittedOn} onChange={set('submittedOn')} />}</Field>
            <Field label={L('Expected by', 'अपेक्षित तिथि')} error={msg('expectedBy')} hint={L('We will remind you one day before.', 'हम एक दिन पहले याद दिलाएंगे।')}>{(id) => <Input id={id} type="date" value={form.expectedBy} onChange={set('expectedBy')} />}</Field>
            <Field label={L('Status', 'स्थिति')}>{(id) => <Select id={id} value={form.status} onChange={set('status')} options={STATUSES.map((s) => ({ value: s, label: statusLabel(s) }))} />}</Field>
            <div className="sm:col-span-2"><Field label={L('Notes', 'नोट्स')} error={msg('notes')}>{(id) => <Textarea id={id} rows={2} value={form.notes} onChange={set('notes')} />}</Field></div>
            <div className="sm:col-span-2 space-y-2">
              <ErrorBox error={formError} />
              <div className="flex gap-2"><Button type="submit" loading={busy}>{L('Save', 'सेव करें')}</Button><Button type="button" variant="secondary" onClick={() => setShowForm(false)}>{L('Cancel', 'रद्द करें')}</Button></div>
            </div>
          </form>
        </Card>
      )}

      <ErrorBox error={error} onRetry={load} />
      {!list && !error && <Spinner />}
      {list?.length === 0 && <EmptyState icon={ClipboardList} title={L('No applications yet', 'अभी कोई आवेदन नहीं')} />}
      <ul className="space-y-3">
        {list?.map((a) => {
          const days = daysUntil(a.expectedBy)
          return (
            <li key={a.id} className="rounded-xl border border-slate-200 bg-white p-4">
              <div className="flex flex-wrap items-start justify-between gap-2">
                <div>
                  <h2 className="font-semibold">{a.title}</h2>
                  <p className="text-sm text-slate-600">{a.department}{a.referenceNo && ` · ${L('Ref', 'संदर्भ')}: ${a.referenceNo}`}</p>
                </div>
                <StatusBadge status={a.status} label={statusLabel(a.status)} size="lg" />
              </div>
              <div className="mt-2 flex flex-wrap gap-x-5 gap-y-1 text-sm text-slate-600">
                <span>{L('Submitted', 'जमा')}: {fmtDate(a.submittedOn, lang)}</span>
                {a.expectedBy && (
                  <span className={days != null && days <= 3 && !['approved', 'rejected', 'closed'].includes(a.status) ? 'font-semibold text-red-700' : ''}>
                    <CalendarClock className="mr-1 inline size-4" aria-hidden />{L('Expected', 'अपेक्षित')}: {fmtDate(a.expectedBy, lang)}
                  </span>
                )}
                {a.portalUrl && <ExternalLink href={a.portalUrl}>{L('Check on official portal', 'आधिकारिक पोर्टल पर देखें')}</ExternalLink>}
              </div>
              {a.notes && <p className="mt-2 text-sm text-slate-700">{a.notes}</p>}
              <div className="mt-3 flex flex-wrap items-center gap-2">
                <label className="text-sm text-slate-600" htmlFor={`st-${a.id}`}>{L('Update status', 'स्थिति बदलें')}:</label>
                <Select id={`st-${a.id}`} className="!w-auto" value={a.status} onChange={async (e) => { await api.patch(`/applications/${a.id}`, fullRecord(a, e.target.value)); load() }}
                  options={STATUSES.map((s) => ({ value: s, label: statusLabel(s) }))} />
                <Button variant="danger" icon={Trash2} className="ml-auto" onClick={async () => { if (confirm(L('Delete this application?', 'यह आवेदन हटाएं?'))) { await api.del(`/applications/${a.id}`); load() } }}>
                  {L('Delete', 'हटाएं')}
                </Button>
              </div>
            </li>
          )
        })}
      </ul>
    </div>
  )
}
