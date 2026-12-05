import { useEffect, useState } from 'react'
import { Copy, Download, FilePen, Printer, Trash2 } from 'lucide-react'
import { useLang } from '../../context/LangContext.jsx'
import { api } from '../../lib/api.js'
import { fmtDateTime } from '../../lib/format.js'
import { Alert, Button, Card, ErrorBox, Field, Input, PageHeader, Select, Spinner, Textarea } from '../../components/ui.jsx'

export default function Drafts() {
  const { L, pick, lang } = useLang()
  const [templates, setTemplates] = useState(null)
  const [tplId, setTplId] = useState('')
  const [tpl, setTpl] = useState(null)
  const [draftLang, setDraftLang] = useState(lang)
  const [inputs, setInputs] = useState({})
  const [errors, setErrors] = useState({})
  const [output, setOutput] = useState(null)
  const [mine, setMine] = useState([])
  const [error, setError] = useState(null)
  const [busy, setBusy] = useState(false)
  const [copied, setCopied] = useState(false)

  const loadMine = () => api.get('/drafts').then((r) => setMine(r.data)).catch(() => {})
  useEffect(() => {
    api.get('/templates').then((r) => setTemplates(r.data)).catch(setError)
    loadMine()
  }, [])
  useEffect(() => {
    if (!tplId) return setTpl(null)
    setOutput(null)
    setErrors({})
    api.get(`/templates/${tplId}`).then((r) => {
      setTpl(r.data)
      setInputs(Object.fromEntries(r.data.fields.map((f) => [f.name, ''])))
    }).catch(setError)
  }, [tplId])

  const submit = async (e) => {
    e.preventDefault()
    const errs = {}
    for (const f of tpl.fields) {
      const v = (inputs[f.name] || '').trim()
      if (f.required && !v) errs[f.name] = L('Required', 'ज़रूरी')
      else if (v.length > (f.maxLen || 300)) errs[f.name] = L(`Max ${f.maxLen} characters`, `अधिकतम ${f.maxLen} अक्षर`)
      else if (/[{}]/.test(v)) errs[f.name] = L('Do not use { or }', '{ या } का उपयोग न करें')
    }
    setErrors(errs)
    if (Object.keys(errs).length) return
    setBusy(true)
    setError(null)
    try {
      const r = await api.post('/drafts', { templateId: tpl.template.id, lang: draftLang, inputs })
      setOutput(r.data)
      loadMine()
    } catch (err) {
      if (err.details) setErrors(err.details)
      setError(err)
    } finally {
      setBusy(false)
    }
  }

  return (
    <div>
      <PageHeader icon={FilePen} title={L('Legal document generator', 'कानूनी दस्तावेज़ जनरेटर')}
        subtitle={L('Prepare a draft affidavit, declaration or undertaking to take to a notary or office.', 'नोटरी या कार्यालय ले जाने के लिए शपथ पत्र, घोषणा या वचन पत्र का मसौदा तैयार करें।')} />
      <Alert tone="warning" className="mb-4" title={L('A draft is not a legal document', 'मसौदा कानूनी दस्तावेज़ नहीं है')}>
        {L('It becomes valid only after it is printed on the correct stamp paper, signed and attested or notarised by an authorised person. LegalEase cannot notarise.',
          'यह तभी मान्य होगा जब इसे सही स्टाम्प पेपर पर छापकर, हस्ताक्षर करके अधिकृत व्यक्ति से सत्यापित या नोटरीकृत कराया जाए। LegalEase नोटरी नहीं कर सकता।')}
      </Alert>
      <ErrorBox error={error} />
      <div className="grid gap-5 lg:grid-cols-2">
        <Card className="no-print">
          {!templates ? <Spinner /> : (
            <div className="grid gap-3 sm:grid-cols-2">
              <Field label={L('Document type', 'दस्तावेज़ प्रकार')} required>
                {(id) => <Select id={id} value={tplId} onChange={(e) => setTplId(e.target.value)} placeholder={L('Choose…', 'चुनें…')} options={templates.map((t) => ({ value: t.slug, label: pick(t, 'title') }))} />}
              </Field>
              <Field label={L('Draft language', 'मसौदे की भाषा')}>
                {(id) => <Select id={id} value={draftLang} onChange={(e) => setDraftLang(e.target.value)} options={[{ value: 'hi', label: 'हिन्दी' }, { value: 'en', label: 'English' }]} />}
              </Field>
            </div>
          )}
          {tpl && (
            <form onSubmit={submit} className="mt-4 space-y-3" noValidate>
              {tpl.fields.map((f) => {
                const long = (f.maxLen || 0) > 300
                return (
                  <Field key={f.name} label={pick(f, 'label')} required={f.required} error={errors[f.name]} hint={`${(inputs[f.name] || '').length}/${f.maxLen || 300}`}>
                    {(id) => {
                      const P = { id, value: inputs[f.name] || '', maxLength: f.maxLen || 300, 'aria-invalid': !!errors[f.name], onChange: (e) => setInputs({ ...inputs, [f.name]: e.target.value }) }
                      return long ? <Textarea {...P} /> : <Input {...P} />
                    }}
                  </Field>
                )
              })}
              <Button type="submit" loading={busy} className="w-full">{L('Generate draft', 'मसौदा बनाएं')}</Button>
            </form>
          )}
        </Card>

        <div className="space-y-4">
          {output && (
            <Card>
              <div className="no-print mb-3 flex flex-wrap gap-2">
                <Button variant="secondary" icon={Copy} onClick={async () => { await navigator.clipboard.writeText(output.output); setCopied(true); setTimeout(() => setCopied(false), 2000) }}>
                  {copied ? L('Copied', 'कॉपी हो गया') : L('Copy', 'कॉपी')}
                </Button>
                <Button variant="secondary" icon={Download} onClick={() => api.download(`/drafts/${output.id}?format=txt`, `draft-${output.id.slice(0, 8)}.txt`)}>{L('Download', 'डाउनलोड')}</Button>
                <Button variant="secondary" icon={Printer} onClick={() => window.print()}>{L('Print', 'प्रिंट')}</Button>
              </div>
              <pre className="max-h-[70vh] overflow-auto whitespace-pre-wrap rounded-lg bg-amber-50/50 p-4 font-sans text-sm leading-relaxed text-slate-900">{output.output}</pre>
            </Card>
          )}
          <Card className="no-print">
            <h2 className="font-bold">{L('My drafts', 'मेरे मसौदे')}</h2>
            {mine.length === 0 ? <p className="mt-2 text-sm text-slate-600">{L('No drafts yet.', 'अभी कोई मसौदा नहीं।')}</p> : (
              <ul className="mt-2 divide-y divide-slate-100">
                {mine.map((d) => (
                  <li key={d.id} className="flex items-center justify-between gap-2 py-2 text-sm">
                    <button className="text-left font-medium text-brand-700 underline" onClick={() => api.get(`/drafts/${d.id}`).then((r) => setOutput(r.data))}>
                      {templates?.find((t) => t.id === d.templateId) ? pick(templates.find((t) => t.id === d.templateId), 'title') : L('Draft', 'मसौदा')} ({d.lang})
                    </button>
                    <span className="flex items-center gap-2 text-xs text-slate-500">
                      {fmtDateTime(d.createdAt, lang)}
                      <button aria-label={L('Delete draft', 'मसौदा हटाएं')} className="rounded p-1.5 text-red-700 hover:bg-red-50"
                        onClick={async () => { if (confirm(L('Delete this draft?', 'यह मसौदा हटाएं?'))) { await api.del(`/drafts/${d.id}`); if (output?.id === d.id) setOutput(null); loadMine() } }}>
                        <Trash2 className="size-4" />
                      </button>
                    </span>
                  </li>
                ))}
              </ul>
            )}
          </Card>
        </div>
      </div>
    </div>
  )
}
