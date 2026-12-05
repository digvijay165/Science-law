import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { Download, Eye, EyeOff, FileCheck2, FileText, Fingerprint, Image as ImageIcon, Lock, Trash2, Upload } from 'lucide-react'
import { useLang } from '../../context/LangContext.jsx'
import { useCapabilities } from '../../context/CapabilitiesContext.jsx'
import { api } from '../../lib/api.js'
import { daysUntil, fmtBytes, fmtDate, shortHash } from '../../lib/format.js'
import { DOC_CATEGORIES } from '../../lib/categories.js'
import { Alert, Button, Card, EmptyState, ErrorBox, FileInput, Input, PageHeader, Select, Spinner } from '../../components/ui.jsx'
import { StatusBadge } from '../../components/StatusBadge.jsx'
import { here } from '../../lib/site.js'

function OCRText({ doc }) {
  const { L } = useLang()
  const [res, setRes] = useState(null)
  const [unmasked, setUnmasked] = useState(false)
  const [error, setError] = useState(null)
  const load = (raw) => api.get(`/documents/${doc.id}/text`, raw ? { masked: 'false' } : undefined).then((r) => { setRes(r.data); setUnmasked(raw) }).catch(setError)
  useEffect(() => { load(false) }, [doc.id])
  if (error) return <ErrorBox error={error} />
  if (!res) return <Spinner />
  if (res.ocrStatus !== 'done') {
    return <p className="text-sm"><StatusBadge status={res.ocrStatus} /> {res.ocrStatus === 'unavailable' ? L('Text reading (Tesseract OCR) is not installed, so no text was read.', 'टेक्स्ट पढ़ने वाला (Tesseract OCR) इंस्टॉल नहीं है, इसलिए टेक्स्ट नहीं पढ़ा गया।') : res.ocrStatus === 'pending' ? L('Reading text… check again in a moment.', 'टेक्स्ट पढ़ा जा रहा है… थोड़ी देर में देखें।') : ''}</p>
  }
  return (
    <div>
      <div className="flex items-center justify-between">
        <p className="text-sm font-semibold">{L('Text found in the document', 'दस्तावेज़ में मिला टेक्स्ट')}</p>
        <button className="flex items-center gap-1 text-sm font-semibold text-brand-700" onClick={() => load(!unmasked)}>
          {unmasked ? <><EyeOff className="size-4" /> {L('Hide numbers', 'नंबर छिपाएं')}</> : <><Eye className="size-4" /> {L('Show full text', 'पूरा टेक्स्ट दिखाएं')}</>}
        </button>
      </div>
      <pre className="mt-1 max-h-60 overflow-auto whitespace-pre-wrap rounded bg-slate-100 p-2 font-sans text-xs">{res.text || L('(empty)', '(खाली)')}</pre>
    </div>
  )
}

function DocRow({ d, onChange }) {
  const { L, lang } = useLang()
  const [open, setOpen] = useState(false)
  const [expiry, setExpiry] = useState(d.expiresOn ? d.expiresOn.slice(0, 10) : '')
  const [busy, setBusy] = useState(false)
  const days = daysUntil(d.expiresOn)
  const save = async (body) => {
    setBusy(true)
    try { await api.patch(`/documents/${d.id}`, body); onChange() } finally { setBusy(false) }
  }
  const Icon = d.mimeType === 'application/pdf' ? FileText : ImageIcon
  return (
    <li className="rounded-xl border border-slate-200 bg-white p-4">
      <div className="flex flex-wrap items-start gap-3">
        <Icon className="size-8 shrink-0 text-slate-400" aria-hidden />
        <div className="min-w-0 flex-1">
          <p className="break-all font-semibold">{d.originalName}</p>
          <p className="text-xs text-slate-500">{fmtBytes(d.sizeBytes)} · {fmtDate(d.createdAt, lang)} · SHA-256 <code title={d.sha256}>{shortHash(d.sha256)}</code></p>
          <div className="mt-2 flex flex-wrap gap-2 text-xs">
            <span className="flex items-center gap-1">{L('Virus scan', 'वायरस स्कैन')}: <StatusBadge status={d.scanStatus} /></span>
            <span className="flex items-center gap-1">{L('Text reading', 'टेक्स्ट पढ़ना')}: <StatusBadge status={d.ocrStatus} label={d.ocrStatus === 'done' ? L('Done', 'पूरा') : undefined} /></span>
            <span className="flex items-center gap-1"><Lock className="size-3.5" /> {L('Encrypted', 'एन्क्रिप्टेड')}</span>
            {d.expiresOn && <span className={days <= 30 ? 'font-semibold text-red-700' : 'text-slate-600'}>{L('Expires', 'समाप्ति')}: {fmtDate(d.expiresOn, lang)}</span>}
          </div>
        </div>
        <div className="flex flex-wrap gap-2">
          <Button variant="secondary" icon={Download} onClick={() => api.download(`/documents/${d.id}/download`, d.originalName)}>{L('Download', 'डाउनलोड')}</Button>
          <Button variant="secondary" onClick={() => setOpen((o) => !o)} aria-expanded={open}>{open ? L('Close', 'बंद करें') : L('Details', 'विवरण')}</Button>
        </div>
      </div>
      {open && (
        <div className="mt-4 grid gap-4 border-t border-slate-100 pt-4 lg:grid-cols-2">
          <div className="space-y-3">
            <label className="block text-sm font-medium">{L('Category', 'श्रेणी')}
              <Select className="mt-1" value={d.category || 'other'} disabled={busy} onChange={(e) => save({ category: e.target.value })}
                options={Object.entries({ ...DOC_CATEGORIES, ...(DOC_CATEGORIES[d.category] ? {} : { [d.category]: [d.category, d.category] }) }).map(([v, [en, hi]]) => ({ value: v, label: L(en, hi) }))} />
            </label>
            <div className="text-sm font-medium">{L('Expiry date (we remind you 30, 7 and 1 day before)', 'समाप्ति तिथि (30, 7 और 1 दिन पहले याद दिलाएंगे)')}
              <div className="mt-1 flex gap-2">
                <Input type="date" value={expiry} onChange={(e) => setExpiry(e.target.value)} aria-label={L('Expiry date', 'समाप्ति तिथि')} />
                <Button variant="secondary" loading={busy} disabled={!expiry} onClick={() => save({ expiresOn: expiry })}>{L('Save', 'सेव')}</Button>
              </div>
            </div>
            <div className="flex flex-wrap gap-2">
              <Link to={`/integrity?doc=${d.id}`} className="inline-flex min-h-10 items-center gap-1 rounded-lg border border-slate-300 px-3 text-sm font-semibold hover:bg-slate-50"><FileCheck2 className="size-4" /> {L('Check integrity', 'अखंडता जांचें')}</Link>
              <Link to={`/doctrace?doc=${d.id}`} className="inline-flex min-h-10 items-center gap-1 rounded-lg border border-slate-300 px-3 text-sm font-semibold hover:bg-slate-50"><Fingerprint className="size-4" /> {L('Monitor for misuse', 'दुरुपयोग की निगरानी')}</Link>
              <Button variant="danger" icon={Trash2} onClick={async () => { if (confirm(here(L, ['Delete this document permanently? The encrypted file is removed from this computer.', 'यह दस्तावेज़ स्थायी रूप से हटाएं? एन्क्रिप्टेड फ़ाइल इस कंप्यूटर से हट जाएगी।'], ['Delete this document permanently? The encrypted file is removed from the server.', 'यह दस्तावेज़ स्थायी रूप से हटाएं? एन्क्रिप्टेड फ़ाइल सर्वर से हट जाएगी।']))) { await api.del(`/documents/${d.id}`); onChange() } }}>{L('Delete', 'हटाएं')}</Button>
            </div>
          </div>
          <OCRText doc={d} />
        </div>
      )}
    </li>
  )
}

export default function Locker() {
  const { L } = useLang()
  const { caps } = useCapabilities()
  const [list, setList] = useState(null)
  const [error, setError] = useState(null)
  const [file, setFile] = useState(null)
  const [progress, setProgress] = useState(0)
  const [busy, setBusy] = useState(false)
  const [result, setResult] = useState(null)
  const [upErr, setUpErr] = useState(null)
  const max = caps?.maxUploadMB || 10

  const load = () => api.get('/documents').then((r) => setList(r.data)).catch(setError)
  useEffect(() => { load() }, [])
  // refresh while text reading is still pending
  useEffect(() => {
    if (!list?.some((d) => d.ocrStatus === 'pending')) return
    const t = setTimeout(load, 4000)
    return () => clearTimeout(t)
  }, [list])

  const upload = async () => {
    if (!file) return setUpErr({ en: 'Choose a file first.', hi: 'पहले फ़ाइल चुनें।' })
    if (!/^(application\/pdf|image\/(jpeg|png|webp))$/.test(file.type)) return setUpErr({ en: 'Only PDF, JPEG, PNG or WebP files.', hi: 'केवल PDF, JPEG, PNG या WebP फ़ाइलें।' })
    if (file.size > max * 1024 * 1024) return setUpErr({ en: `The file is larger than ${max} MB.`, hi: `फ़ाइल ${max} MB से बड़ी है।` })
    setBusy(true)
    setUpErr(null)
    setResult(null)
    setProgress(0)
    try {
      const r = await api.upload('/documents', file, {}, setProgress)
      setResult(r.data)
      setFile(null)
      load()
    } catch (e) {
      setUpErr(e)
    } finally {
      setBusy(false)
    }
  }

  return (
    <div>
      <PageHeader icon={Lock} title={L('Secure document locker', 'सुरक्षित दस्तावेज़ लॉकर')}
        subtitle={here(L, ['Files are encrypted (AES-256) and stored only on this computer. Only you can open them.', 'फ़ाइलें एन्क्रिप्ट (AES-256) होकर केवल इसी कंप्यूटर पर रखी जाती हैं। केवल आप इन्हें खोल सकते हैं।'], ['Files are encrypted (AES-256) and stored on the LegalEase server. Only your account can download them.', 'फ़ाइलें एन्क्रिप्ट (AES-256) होकर LegalEase सर्वर पर रखी जाती हैं। केवल आपका खाता इन्हें डाउनलोड कर सकता है।'])} />
      <div className="grid gap-5 lg:grid-cols-3">
        <Card className="space-y-3 lg:col-span-1">
          <h2 className="flex items-center gap-2 font-bold"><Upload className="size-5" /> {L('Add a document', 'दस्तावेज़ जोड़ें')}</h2>
          <FileInput accept="application/pdf,image/jpeg,image/png,image/webp" file={file} onFile={(f) => { setFile(f); setResult(null) }} hint={L(`PDF, JPEG, PNG or WebP up to ${max} MB`, `PDF, JPEG, PNG या WebP, ${max} MB तक`)} />
          {busy && <div className="h-2 rounded bg-slate-200"><div className="h-2 rounded bg-brand-600" style={{ width: `${progress}%` }} /></div>}
          <ErrorBox error={upErr} />
          <Button onClick={upload} loading={busy} icon={Upload} className="w-full">{L('Upload securely', 'सुरक्षित अपलोड')}</Button>
          {result && (
            <Alert tone={result.duplicate ? 'info' : result.scan.status === 'clean' ? 'success' : 'warning'}
              title={result.duplicate ? L('You already have this exact file', 'यह फ़ाइल पहले से है') : L('Saved and encrypted', 'सेव और एन्क्रिप्ट हो गया')}>
              <p>{L('Virus scan', 'वायरस स्कैन')}: <StatusBadge status={result.scan.status} /></p>
              {result.scan.status === 'unavailable' && <p className="mt-1 text-xs">{L('The file was NOT scanned for viruses because ClamAV is not running.', 'ClamAV नहीं चल रहा, इसलिए फ़ाइल की वायरस जांच नहीं हुई।')}</p>}
            </Alert>
          )}
          <ul className="space-y-1 text-xs text-slate-500">
            <li>✓ {L('File type checked from its contents, not its name', 'फ़ाइल प्रकार नाम से नहीं, सामग्री से जांचा जाता है')}</li>
            <li>✓ {L('Fingerprint (SHA-256) saved to detect changes', 'बदलाव पकड़ने के लिए फ़िंगरप्रिंट (SHA-256) सेव')}</li>
            <li>✓ {L('Duplicates detected', 'डुप्लिकेट पहचाने जाते हैं')}</li>
          </ul>
        </Card>
        <div className="lg:col-span-2">
          <ErrorBox error={error} onRetry={load} />
          {!list && !error && <Spinner />}
          {list?.length === 0 && <EmptyState icon={Lock} title={L('Your locker is empty', 'आपका लॉकर खाली है')}>{L('Upload your first document.', 'अपना पहला दस्तावेज़ अपलोड करें।')}</EmptyState>}
          <ul className="space-y-3">{list?.map((d) => <DocRow key={d.id} d={d} onChange={load} />)}</ul>
        </div>
      </div>
    </div>
  )
}
