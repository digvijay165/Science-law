import { useState } from 'react'
import { Copy, Download, EyeOff } from 'lucide-react'
import { useLang } from '../../context/LangContext.jsx'
import { useCapabilities } from '../../context/CapabilitiesContext.jsx'
import { api, http, normalizeError } from '../../lib/api.js'
import { Alert, Button, Card, ErrorBox, FileInput, PageHeader, Tabs, Textarea } from '../../components/ui.jsx'

export default function Redact() {
  const { L } = useLang()
  const { caps } = useCapabilities()
  const [tab, setTab] = useState('text')
  const [text, setText] = useState('')
  const [res, setRes] = useState(null)
  const [file, setFile] = useState(null)
  const [img, setImg] = useState(null)
  const [error, setError] = useState(null)
  const [busy, setBusy] = useState(false)

  const doText = async () => {
    if (!text.trim()) return
    setBusy(true)
    setError(null)
    try {
      setRes((await api.post('/cyber/redact/text', { text })).data)
    } catch (e) {
      setError(e)
    } finally {
      setBusy(false)
    }
  }
  const doImage = async () => {
    if (!file) return
    setBusy(true)
    setError(null)
    setImg(null)
    try {
      const fd = new FormData()
      fd.append('file', file)
      const r = await http.post('/cyber/redact/image', fd, { responseType: 'blob' })
      setImg({ url: URL.createObjectURL(r.data), count: Number(r.headers['x-redacted-count'] || 0), kinds: r.headers['x-redacted-kinds'] || '' })
    } catch (e) {
      // error bodies arrive as a Blob when responseType is blob
      try {
        const body = JSON.parse(await e?.response?.data?.text?.())
        setError(normalizeError({ response: { status: e.response.status, data: body } }))
      } catch {
        setError(e)
      }
    } finally {
      setBusy(false)
    }
  }
  return (
    <div>
      <PageHeader icon={EyeOff} title={L('Hide personal information', 'निजी जानकारी छिपाएं')}
        subtitle={L('Mask Aadhaar, PAN, phone, bank and card numbers before you share text or a photo.', 'टेक्स्ट या फ़ोटो साझा करने से पहले आधार, PAN, फ़ोन, बैंक और कार्ड नंबर छिपाएं।')} />
      <Tabs value={tab} onChange={setTab} tabs={[{ value: 'text', label: L('Text', 'टेक्स्ट') }, { value: 'image', label: L('Photo', 'फ़ोटो') }]} />
      <ErrorBox error={error} />
      {tab === 'text' ? (
        <div className="grid gap-5 lg:grid-cols-2">
          <Card className="space-y-3">
            <Textarea rows={8} value={text} onChange={(e) => setText(e.target.value)} aria-label={L('Text to mask', 'छिपाने वाला टेक्स्ट')} placeholder={L('Paste text here…', 'टेक्स्ट यहाँ डालें…')} />
            <Button onClick={doText} loading={busy} icon={EyeOff}>{L('Hide numbers', 'नंबर छिपाएं')}</Button>
          </Card>
          {res && (
            <Card>
              <div className="flex items-center justify-between">
                <h2 className="font-bold">{L('Masked text', 'छिपाया गया टेक्स्ट')}</h2>
                <Button variant="secondary" icon={Copy} onClick={() => navigator.clipboard.writeText(res.redacted)}>{L('Copy', 'कॉपी')}</Button>
              </div>
              <pre className="mt-2 whitespace-pre-wrap rounded-lg bg-slate-100 p-3 font-sans text-sm">{res.redacted}</pre>
              <p className="mt-2 text-sm text-slate-600">
                {Object.keys(res.found || {}).length ? L('Hidden: ', 'छिपाया गया: ') + Object.entries(res.found).map(([k, n]) => `${k} ×${n}`).join(', ') : L('No personal numbers found.', 'कोई निजी नंबर नहीं मिला।')}
              </p>
            </Card>
          )}
        </div>
      ) : (
        <div className="grid gap-5 lg:grid-cols-2">
          <Card className="space-y-3">
            {caps && !caps.ocr && (
              <Alert tone="unavailable" title={L('Photo masking is not available', 'फ़ोटो छिपाना उपलब्ध नहीं')}>
                {L('It needs Tesseract OCR to find numbers in the photo. It is not installed, so the photo would NOT be masked.', 'फ़ोटो में नंबर खोजने के लिए Tesseract OCR चाहिए। यह इंस्टॉल नहीं है, इसलिए फ़ोटो छिपाई नहीं जाएगी।')}
              </Alert>
            )}
            <FileInput accept="image/jpeg,image/png,image/webp" file={file} onFile={setFile} />
            <Button onClick={doImage} loading={busy} disabled={!caps?.ocr} icon={EyeOff}>{L('Mask photo', 'फ़ोटो छिपाएं')}</Button>
          </Card>
          {img && (
            <Card>
              <p className="text-sm font-semibold">{img.count ? L(`${img.count} item(s) blacked out: ${img.kinds}`, `${img.count} चीज़ें काली की गईं: ${img.kinds}`) : L('No personal numbers were found by OCR. Check the photo yourself before sharing.', 'OCR को कोई निजी नंबर नहीं मिला। साझा करने से पहले फ़ोटो स्वयं जांचें।')}</p>
              <img src={img.url} alt={L('Masked photo', 'छिपाई गई फ़ोटो')} className="mt-2 rounded-lg border" />
              <a href={img.url} download="redacted.png" className="mt-2 inline-flex items-center gap-1 font-semibold text-brand-700 underline"><Download className="size-4" /> {L('Download', 'डाउनलोड')}</a>
            </Card>
          )}
        </div>
      )}
    </div>
  )
}
