import { useEffect, useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import { Flag, PhoneCall } from 'lucide-react'
import { useLang } from '../../context/LangContext.jsx'
import { api } from '../../lib/api.js'
import { fmtDateTime } from '../../lib/format.js'
import { Alert, Button, Card, EmptyState, ErrorBox, ExternalLink, Field, PageHeader, Select, Spinner, Textarea } from '../../components/ui.jsx'
import { StatusBadge } from '../../components/StatusBadge.jsx'

export default function Reports() {
  const { L, lang, pickMsg } = useLang()
  const [params] = useSearchParams()
  const matchId = params.get('match')
  const [docs, setDocs] = useState([])
  const [list, setList] = useState(null)
  const [documentId, setDocumentId] = useState('')
  const [description, setDescription] = useState('')
  const [fieldErr, setFieldErr] = useState('')
  const [done, setDone] = useState(null)
  const [error, setError] = useState(null)
  const [busy, setBusy] = useState(false)

  const load = () => api.get('/doctrace/reports').then((r) => setList(r.data)).catch(setError)
  useEffect(() => {
    load()
    api.get('/documents').then((r) => setDocs(r.data)).catch(() => {})
  }, [])

  const submit = async (e) => {
    e.preventDefault()
    const d = description.trim()
    if (d.length < 10) return setFieldErr(L('Describe what happened in at least 10 characters.', 'कम से कम 10 अक्षरों में बताएं कि क्या हुआ।'))
    setFieldErr('')
    setBusy(true)
    setError(null)
    try {
      const body = { description: d }
      if (matchId) body.matchId = matchId
      if (documentId) body.documentId = documentId
      const r = await api.post('/doctrace/reports', body)
      setDone(r.data)
      setDescription('')
      load()
    } catch (err) {
      setError(err)
    } finally {
      setBusy(false)
    }
  }

  return (
    <div>
      <PageHeader icon={Flag} title={L('Report document misuse', 'दस्तावेज़ दुरुपयोग की शिकायत')}
        subtitle={L('Keep a dated record of misuse of your documents. An administrator reviews reports.', 'अपने दस्तावेज़ों के दुरुपयोग का तारीख सहित रिकॉर्ड रखें। एडमिन शिकायतों की समीक्षा करते हैं।')} />
      <Alert tone="warning" className="mb-4" title={L('This is not a police complaint', 'यह पुलिस शिकायत नहीं है')}>
        <span>{L('For fraud or identity theft, also report at', 'ठगी या पहचान चोरी के लिए यहाँ भी शिकायत करें:')} <ExternalLink href="https://cybercrime.gov.in" /> {L('or call', 'या कॉल करें')} <a className="font-semibold" href="tel:1930">1930</a>.</span>
      </Alert>
      <div className="grid gap-5 lg:grid-cols-2">
        <Card>
          <form onSubmit={submit} className="space-y-3" noValidate>
            {matchId && <Alert tone="info">{L('This report is linked to a DocTrace match.', 'यह शिकायत DocTrace मिलान से जुड़ी है।')}</Alert>}
            <Field label={L('Which document? (optional)', 'कौन सा दस्तावेज़? (वैकल्पिक)')}>
              {(id) => <Select id={id} value={documentId} onChange={(e) => setDocumentId(e.target.value)} placeholder={L('Not in my locker', 'मेरे लॉकर में नहीं')} options={docs.map((d) => ({ value: d.id, label: d.originalName }))} />}
            </Field>
            <Field label={L('What happened?', 'क्या हुआ?')} required error={fieldErr} hint={`${description.length}/2000`}>
              {(id) => <Textarea id={id} rows={5} maxLength={2000} value={description} onChange={(e) => setDescription(e.target.value)} aria-invalid={!!fieldErr}
                placeholder={L('e.g. My income certificate was shared in a WhatsApp group without permission.', 'जैसे मेरा आय प्रमाण पत्र बिना अनुमति WhatsApp ग्रुप में साझा किया गया।')} />}
            </Field>
            <ErrorBox error={error} />
            <Button type="submit" loading={busy} icon={Flag} className="w-full">{L('Submit report', 'शिकायत जमा करें')}</Button>
          </form>
          {done && (
            <Alert tone="success" className="mt-4" title={L('Report saved', 'शिकायत सेव हो गई')}>
              <ul className="list-disc space-y-1 pl-5">{done.nextSteps?.map((s, i) => <li key={i}>{pickMsg(s)}</li>)}</ul>
            </Alert>
          )}
        </Card>
        <Card>
          <h2 className="font-bold">{L('My reports', 'मेरी शिकायतें')}</h2>
          {!list && !error && <Spinner />}
          {list?.length === 0 && <EmptyState title={L('No reports', 'कोई शिकायत नहीं')} />}
          <ul className="mt-2 divide-y divide-slate-100">
            {list?.map((r) => (
              <li key={r.id} className="py-3">
                <div className="flex items-center justify-between gap-2"><span className="text-xs text-slate-500">{fmtDateTime(r.createdAt, lang)}</span><StatusBadge status={r.status} /></div>
                <p className="mt-1 text-sm">{r.description}</p>
              </li>
            ))}
          </ul>
          <p className="mt-3 flex items-center gap-2 text-sm font-semibold text-red-700"><PhoneCall className="size-4" /> {L('Cyber fraud helpline: 1930', 'साइबर ठगी हेल्पलाइन: 1930')}</p>
        </Card>
      </div>
    </div>
  )
}
