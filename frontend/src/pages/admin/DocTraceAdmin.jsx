// Admins decide exactly which sources DocTrace may search: a folder on this computer or a
// public RSS feed – never open-ended web scraping. The terms note records why use is allowed.
import { useEffect, useState } from 'react'
import { Plus, RefreshCw } from 'lucide-react'
import { useLang } from '../../context/LangContext.jsx'
import { api } from '../../lib/api.js'
import { fmtDateTime } from '../../lib/format.js'
import { rules, validate } from '../../lib/validate.js'
import { Alert, Button, Card, EmptyState, ErrorBox, Field, Input, Select, Spinner, Textarea } from '../../components/ui.jsx'
import { StatusBadge } from '../../components/StatusBadge.jsx'

const empty = { name: '', kind: 'local_folder', location: '', termsNote: '' }

export default function DocTraceAdmin() {
  const { L, lang } = useLang()
  const [sources, setSources] = useState(null)
  const [reports, setReports] = useState(null)
  const [form, setForm] = useState(empty)
  const [errors, setErrors] = useState({})
  const [error, setError] = useState(null)
  const [busy, setBusy] = useState('')
  const [note, setNote] = useState('')

  const load = async () => {
    try {
      const [s, r] = await Promise.all([api.get('/doctrace/sources'), api.get('/admin/doctrace/reports', { limit: 100 })])
      setSources(s.data.sources)
      setReports(r.data)
    } catch (e) {
      setError(e)
    }
  }
  useEffect(() => { load() }, [])
  const act = async (key, fn) => {
    setBusy(key)
    setError(null)
    setNote('')
    try {
      await fn()
      await load()
    } catch (e) {
      setError(e)
    } finally {
      setBusy('')
    }
  }

  const create = (e) => {
    e.preventDefault()
    const errs = validate({
      name: [rules.required, rules.min(2), rules.max(120)],
      location: form.kind === 'rss' ? [rules.required, rules.url] : [rules.required, rules.max(500)],
      termsNote: [rules.required, rules.min(10), rules.max(1000)],
    }, form)
    setErrors(errs)
    if (Object.keys(errs).length) return
    act('create', async () => {
      await api.post('/admin/doctrace/sources', form)
      setForm(empty)
    })
  }
  const set = (k) => (e) => setForm({ ...form, [k]: e.target.value })
  const msg = (k) => errors[k] && L(...errors[k])

  return (
    <div className="space-y-5">
      <ErrorBox error={error} />
      {note && <Alert tone="success">{note}</Alert>}
      <div className="grid gap-5 lg:grid-cols-3">
        <Card className="lg:col-span-2">
          <h2 className="font-bold">{L('Sources DocTrace may search', 'DocTrace द्वारा खोजे जाने वाले स्रोत')}</h2>
          {!sources ? (!error && <Spinner />) : sources.length === 0 ? <EmptyState title={L('No sources yet', 'अभी कोई स्रोत नहीं')} /> : (
            <ul className="mt-2 divide-y divide-slate-100">
              {sources.map((s) => (
                <li key={s.id} className="flex flex-wrap items-start justify-between gap-2 py-3 text-sm">
                  <div className="min-w-0">
                    <p className="font-semibold">{s.name} <span className="text-xs font-normal text-slate-500">({s.kind === 'rss' ? 'RSS' : L('local folder', 'स्थानीय फ़ोल्डर')})</span></p>
                    <p className="break-all text-xs text-slate-500">{s.location}</p>
                    <p className="text-xs text-slate-600">{s.itemsIndexed} {L('items', 'आइटम')} · {L('synced', 'सिंक')} {fmtDateTime(s.lastSynced, lang)}</p>
                    <p className="text-xs italic text-slate-500">{s.termsNote}</p>
                  </div>
                  <div className="flex items-center gap-2">
                    <label className="inline-flex items-center gap-1 text-xs">
                      <input type="checkbox" className="size-4" checked={s.enabled} onChange={(e) => act(s.id + 'e', () => api.patch(`/admin/doctrace/sources/${s.id}`, { enabled: e.target.checked }))} />
                      {L('Enabled', 'चालू')}
                    </label>
                    <Button variant="secondary" icon={RefreshCw} loading={busy === s.id}
                      onClick={() => act(s.id, async () => {
                        const r = await api.post(`/admin/doctrace/sources/${s.id}/sync`)
                        setNote(L(`${s.name}: ${r.data.itemsIndexed} items indexed.`, `${s.name}: ${r.data.itemsIndexed} आइटम जोड़े गए।`))
                      })}>
                      {L('Sync now', 'अभी सिंक करें')}
                    </Button>
                  </div>
                </li>
              ))}
            </ul>
          )}
        </Card>
        <Card>
          <h2 className="font-bold">{L('Add a source', 'स्रोत जोड़ें')}</h2>
          <form onSubmit={create} noValidate className="mt-2 space-y-3">
            <Field label={L('Name', 'नाम')} required error={msg('name')}>{(id) => <Input id={id} value={form.name} onChange={set('name')} />}</Field>
            <Field label={L('Type', 'प्रकार')}>
              {(id) => <Select id={id} value={form.kind} onChange={set('kind')}
                options={[{ value: 'local_folder', label: L('Folder on this computer', 'इस कंप्यूटर का फ़ोल्डर') }, { value: 'rss', label: L('Public RSS feed', 'सार्वजनिक RSS फ़ीड') }]} />}
            </Field>
            <Field label={form.kind === 'rss' ? L('Feed URL', 'फ़ीड URL') : L('Folder path', 'फ़ोल्डर पथ')} required error={msg('location')}>
              {(id) => <Input id={id} value={form.location} onChange={set('location')} placeholder={form.kind === 'rss' ? 'https://' : './data/doctrace-demo-source'} />}
            </Field>
            <Field label={L('Why are we allowed to use it?', 'हम इसे क्यों इस्तेमाल कर सकते हैं?')} required error={msg('termsNote')}>
              {(id) => <Textarea id={id} rows={2} value={form.termsNote} onChange={set('termsNote')} placeholder={L('e.g. Public feed; its terms allow automated reading.', 'जैसे सार्वजनिक फ़ीड; शर्तें स्वचालित पढ़ने की अनुमति देती हैं।')} />}
            </Field>
            <Button type="submit" icon={Plus} loading={busy === 'create'} className="w-full">{L('Add source', 'स्रोत जोड़ें')}</Button>
          </form>
        </Card>
      </div>
      <Card>
        <h2 className="font-bold">{L('Misuse reports', 'दुरुपयोग शिकायतें')}</h2>
        {!reports ? (!error && <Spinner />) : reports.length === 0 ? <EmptyState title={L('No reports', 'कोई शिकायत नहीं')} /> : (
          <ul className="mt-2 divide-y divide-slate-100">
            {reports.map((r) => (
              <li key={r.id} className="flex flex-wrap items-start justify-between gap-3 py-3 text-sm">
                <div className="max-w-2xl">
                  <p className="text-xs text-slate-500">{fmtDateTime(r.createdAt, lang)}{r.matchId && ' · ' + L('linked to a DocTrace match', 'DocTrace मिलान से जुड़ी')}</p>
                  <p>{r.description}</p>
                </div>
                <div className="flex items-center gap-2">
                  <StatusBadge status={r.status} />
                  <Select aria-label={L('Change status', 'स्थिति बदलें')} className="!w-auto !py-1" value={r.status}
                    onChange={(e) => act(r.id, () => api.patch(`/admin/doctrace/reports/${r.id}`, { status: e.target.value }))}
                    options={[{ value: 'open', label: L('Open', 'खुला') }, { value: 'reviewing', label: L('Reviewing', 'समीक्षा में') }, { value: 'closed', label: L('Closed', 'बंद') }]} />
                </div>
              </li>
            ))}
          </ul>
        )}
      </Card>
    </div>
  )
}
