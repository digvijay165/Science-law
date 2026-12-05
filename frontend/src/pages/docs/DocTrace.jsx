import { useEffect, useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { Database, Fingerprint, Flag, Play, Trash2 } from 'lucide-react'
import { useLang } from '../../context/LangContext.jsx'
import { api } from '../../lib/api.js'
import { fmtDateTime } from '../../lib/format.js'
import { Alert, Button, Card, EmptyState, ErrorBox, Input, PageHeader, Select, Spinner } from '../../components/ui.jsx'
import { StatusBadge } from '../../components/StatusBadge.jsx'

const MATCH = { exact: ['Exact copy', 'हूबहू कॉपी'], perceptual: ['Looks the same (resized or re-saved)', 'दिखने में समान (आकार बदला या दोबारा सेव)'], text: ['Same text', 'समान टेक्स्ट'] }

function RunView({ runId }) {
  const { L, lang, pickMsg } = useLang()
  const [res, setRes] = useState(null)
  const [error, setError] = useState(null)
  useEffect(() => { setRes(null); api.get(`/doctrace/runs/${runId}`).then((r) => setRes(r.data)).catch(setError) }, [runId])
  if (error) return <ErrorBox error={error} />
  if (!res) return <Spinner />
  const m = res.matchesForThisDocument || []
  return (
    <Card className="space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h2 className="font-bold">{L('Search result', 'खोज परिणाम')} · {fmtDateTime(res.run.startedAt, lang)}</h2>
        <StatusBadge status={res.run.status === 'error' ? 'failed' : m.length ? 'suspicious' : 'done'} size="lg"
          label={res.run.status === 'error' ? undefined : m.length ? L(`${m.length} possible cop${m.length > 1 ? 'ies' : 'y'} found`, `${m.length} संभावित कॉपी मिली`) : L('No copies found in these sources', 'इन स्रोतों में कोई कॉपी नहीं मिली')} />
      </div>
      {res.run.error && <Alert tone="danger">{res.run.error}</Alert>}
      <div>
        <h3 className="text-sm font-semibold">{L('Where we looked', 'हमने कहाँ खोजा')} ({res.run.itemsChecked} {L('items', 'आइटम')})</h3>
        <ul className="mt-1 space-y-1 text-sm">
          {res.sourcesSearched?.map((s) => <li key={s.id} className="flex items-center gap-2"><Database className="size-4 text-slate-400" /> {s.name} <span className="text-xs text-slate-500">({s.kind}, {s.itemsIndexed})</span></li>)}
        </ul>
      </div>
      {m.length > 0 && (
        <ul className="space-y-2">
          {m.map((x) => (
            <li key={x.id} className="rounded-lg border border-amber-300 bg-amber-50 p-3 text-sm">
              <p className="font-semibold">{L(...(MATCH[x.matchType] || [x.matchType, x.matchType]))} · {Math.round(x.score * 100)}% {L('similar', 'समान')}</p>
              <p className="text-slate-700">{L('Source', 'स्रोत')}: {x.source} · {x.title || x.externalRef}</p>
              {x.excerptMasked && <p className="mt-1 text-xs text-slate-600">“{x.excerptMasked}”</p>}
              <Link to={`/reports?match=${x.id}`} className="mt-2 inline-flex items-center gap-1 font-semibold text-red-700 underline"><Flag className="size-4" /> {L('Report misuse', 'दुरुपयोग की शिकायत करें')}</Link>
            </li>
          ))}
        </ul>
      )}
      <Alert tone="info" title={L('What this search covers', 'यह खोज कहाँ तक है')}>{pickMsg(res.coverage)}</Alert>
    </Card>
  )
}

export default function DocTrace() {
  const { L, lang, pickMsg } = useLang()
  const [params, setParams] = useSearchParams()
  const [monitors, setMonitors] = useState(null)
  const [docs, setDocs] = useState([])
  const [sources, setSources] = useState(null)
  const [runs, setRuns] = useState({})
  const [runId, setRunId] = useState(params.get('run') || '')
  const [newDoc, setNewDoc] = useState(params.get('doc') || '')
  const [label, setLabel] = useState('')
  const [busy, setBusy] = useState('')
  const [error, setError] = useState(null)

  const load = async () => {
    try {
      const [m, d, s] = await Promise.all([api.get('/doctrace/monitors'), api.get('/documents'), api.get('/doctrace/sources')])
      setMonitors(m.data)
      setDocs(d.data)
      setSources(s.data)
      const all = await Promise.all(m.data.map((x) => api.get(`/doctrace/monitors/${x.id}/runs`).then((r) => [x.id, r.data])))
      setRuns(Object.fromEntries(all))
    } catch (e) {
      setError(e)
    }
  }
  useEffect(() => { load() }, [])

  const create = async (e) => {
    e.preventDefault()
    if (!newDoc) return setError({ en: 'Choose a document to monitor.', hi: 'निगरानी के लिए दस्तावेज़ चुनें।' })
    setBusy('create')
    setError(null)
    try {
      await api.post('/doctrace/monitors', { documentId: newDoc, label: label.trim() })
      setNewDoc(''); setLabel(''); setParams({}, { replace: true })
      load()
    } catch (err) { setError(err) } finally { setBusy('') }
  }
  const runNow = async (id) => {
    setBusy(id)
    setError(null)
    try {
      const r = await api.post(`/doctrace/monitors/${id}/run`)
      setRunId(r.data.run?.id || r.data.id)
      load()
    } catch (err) { setError(err) } finally { setBusy('') }
  }
  const docName = (id) => docs.find((d) => d.id === id)?.originalName || id

  return (
    <div>
      <PageHeader icon={Fingerprint} title={L('DocTrace document monitoring', 'DocTrace दस्तावेज़ निगरानी')}
        subtitle={L('Looks for copies of your document – even resized or re-saved – in the sources listed below.', 'नीचे दिए स्रोतों में आपके दस्तावेज़ की कॉपी खोजता है – आकार बदलने या दोबारा सेव होने पर भी।')} />
      {sources && <Alert tone="warning" className="mb-4" title={L('Limited coverage', 'सीमित दायरा')}>{pickMsg(sources.coverage)}</Alert>}
      <ErrorBox error={error} />
      <div className="grid gap-5 lg:grid-cols-3">
        <div className="space-y-4">
          <Card>
            <h2 className="font-bold">{L('Monitor a document', 'दस्तावेज़ की निगरानी करें')}</h2>
            {docs.length === 0 && monitors ? (
              <p className="mt-2 text-sm">{L('First add a document to your', 'पहले अपने')} <Link to="/locker" className="font-semibold text-brand-700 underline">{L('locker', 'लॉकर')}</Link>{L('.', ' में दस्तावेज़ जोड़ें।')}</p>
            ) : (
              <form onSubmit={create} className="mt-3 space-y-3">
                <Select aria-label={L('Document', 'दस्तावेज़')} value={newDoc} onChange={(e) => setNewDoc(e.target.value)} placeholder={L('Choose a document…', 'दस्तावेज़ चुनें…')} options={docs.map((d) => ({ value: d.id, label: d.originalName }))} />
                <Input aria-label={L('Label', 'नाम')} maxLength={80} value={label} onChange={(e) => setLabel(e.target.value)} placeholder={L('Label, e.g. My PAN card', 'नाम, जैसे मेरा PAN कार्ड')} />
                <Button type="submit" loading={busy === 'create'} className="w-full">{L('Start monitoring', 'निगरानी शुरू करें')}</Button>
              </form>
            )}
          </Card>
          <Card>
            <h2 className="font-bold">{L('Sources searched', 'खोजे जाने वाले स्रोत')}</h2>
            {!sources ? <Spinner /> : sources.sources.length === 0 ? <p className="mt-2 text-sm text-slate-600">{L('No sources registered yet. An administrator adds them.', 'अभी कोई स्रोत नहीं। एडमिन इन्हें जोड़ते हैं।')}</p> : (
              <ul className="mt-2 space-y-2 text-sm">
                {sources.sources.map((s) => (
                  <li key={s.id}><p className="font-medium">{s.name}</p><p className="text-xs text-slate-500">{s.kind === 'rss' ? L('Public news feed', 'सार्वजनिक समाचार फ़ीड') : L('Folder on this computer', 'इस कंप्यूटर का फ़ोल्डर')} · {s.itemsIndexed ?? 0} {L('items', 'आइटम')} · {L('updated', 'अपडेट')} {fmtDateTime(s.lastSynced, lang)}</p></li>
                ))}
              </ul>
            )}
          </Card>
        </div>
        <div className="space-y-4 lg:col-span-2">
          {!monitors && !error && <Spinner />}
          {monitors?.length === 0 && <EmptyState icon={Fingerprint} title={L('No documents monitored yet', 'अभी किसी दस्तावेज़ की निगरानी नहीं')} />}
          <ul className="space-y-3">
            {monitors?.map((m) => {
              const last = runs[m.id]?.[0]
              return (
                <li key={m.id} className="rounded-xl border border-slate-200 bg-white p-4">
                  <div className="flex flex-wrap items-start justify-between gap-2">
                    <div>
                      <p className="font-semibold">{m.label || docName(m.documentId)}</p>
                      <p className="text-xs text-slate-500">{docName(m.documentId)}</p>
                      <p className="mt-1 text-sm">{last ? <>{L('Last search', 'पिछली खोज')}: {fmtDateTime(last.startedAt, lang)} · <StatusBadge status={last.status === 'error' ? 'failed' : last.matchesFound ? 'suspicious' : 'done'} label={last.status === 'error' ? undefined : last.matchesFound ? L(`${last.matchesFound} possible`, `${last.matchesFound} संभावित`) : L('No copies found', 'कोई कॉपी नहीं')} /></> : L('Not searched yet', 'अभी खोजा नहीं गया')}</p>
                    </div>
                    <div className="flex gap-2">
                      <Button icon={Play} loading={busy === m.id} onClick={() => runNow(m.id)}>{L('Search now', 'अभी खोजें')}</Button>
                      <Button variant="danger" icon={Trash2} aria-label={L('Stop monitoring', 'निगरानी बंद करें')} onClick={async () => { if (confirm(L('Stop monitoring this document?', 'इस दस्तावेज़ की निगरानी बंद करें?'))) { await api.del(`/doctrace/monitors/${m.id}`); load() } }} />
                    </div>
                  </div>
                  {runs[m.id]?.length > 0 && (
                    <div className="mt-2 flex flex-wrap gap-2 text-xs">
                      {runs[m.id].slice(0, 5).map((r) => (
                        <button key={r.id} onClick={() => setRunId(r.id)} className={`rounded-full border px-2.5 py-1 ${runId === r.id ? 'border-brand-600 bg-brand-50' : 'border-slate-300'}`}>
                          {fmtDateTime(r.startedAt, lang)} · {r.matchesFound}
                        </button>
                      ))}
                    </div>
                  )}
                </li>
              )
            })}
          </ul>
          {runId && <RunView runId={runId} />}
        </div>
      </div>
    </div>
  )
}
