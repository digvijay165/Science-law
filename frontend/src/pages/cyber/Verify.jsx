import { useState } from 'react'
import { Link } from 'react-router-dom'
import { Camera, CheckSquare, QrCode, Stamp } from 'lucide-react'
import { useLang } from '../../context/LangContext.jsx'
import { LinkLookupNote } from "../../components/LinkLookupNote.jsx"
import { useCapabilities } from '../../context/CapabilitiesContext.jsx'
import { api } from '../../lib/api.js'
import { Alert, Button, Card, Disclaimer, ErrorBox, FileInput, Input, PageHeader, Tabs } from '../../components/ui.jsx'
import { ResultPanel } from '../../components/ResultPanel.jsx'
import { StatusBadge } from '../../components/StatusBadge.jsx'
import { DocAnalysis } from '../../components/DocAnalysis.jsx'

function QRCheck() {
  const { L } = useLang()
  const [file, setFile] = useState(null)
  const [payload, setPayload] = useState('')
  const [res, setRes] = useState(null)
  const [error, setError] = useState(null)
  const [busy, setBusy] = useState(false)

  const run = async (kind) => {
    setBusy(true)
    setError(null)
    setRes(null)
    try {
      if (kind === 'image') {
        if (!file) throw { en: 'Choose a photo of the QR code.', hi: 'QR कोड की फ़ोटो चुनें।' }
        setRes(await api.upload('/cyber/qr', file))
      } else {
        if (!payload.trim()) throw { en: 'Paste the QR text or link.', hi: 'QR का टेक्स्ट या लिंक डालें।' }
        setRes(await api.post('/cyber/qr', { payload: payload.trim() }))
      }
    } catch (err) {
      setError(err)
    } finally {
      setBusy(false)
    }
  }
  const d = res?.data
  const typeLabel = { upi: L('UPI payment', 'UPI भुगतान'), url: L('Website link', 'वेबसाइट लिंक'), wifi: 'Wi-Fi', tel: L('Phone / SMS', 'फ़ोन / SMS'), text: L('Plain text', 'साधारण टेक्स्ट') }
  return (
    <div className="grid gap-5 lg:grid-cols-2">
      <Card className="space-y-4">
        <div>
          <h2 className="font-bold">{L('Photo of a QR code', 'QR कोड की फ़ोटो')}</h2>
          <p className="text-sm text-slate-600">{L('On a phone you can take the photo directly.', 'फ़ोन पर आप सीधे फ़ोटो ले सकते हैं।')}</p>
          <div className="mt-2"><FileInput accept="image/*" capture="environment" file={file} onFile={setFile} /></div>
          <LinkLookupNote />
          <Button className="mt-2 w-full" icon={Camera} loading={busy} onClick={() => run('image')}>{L('Read & check QR', 'QR पढ़ें व जांचें')}</Button>
        </div>
        <div className="border-t border-slate-200 pt-4">
          <h2 className="font-bold">{L('…or paste what the QR contains', '…या QR में लिखा टेक्स्ट डालें')}</h2>
          <Input className="mt-2" value={payload} onChange={(e) => setPayload(e.target.value)} placeholder="upi://pay?… / https://…" aria-label={L('QR content', 'QR सामग्री')} />
          <Button variant="secondary" className="mt-2 w-full" loading={busy} onClick={() => run('text')}>{L('Check text', 'टेक्स्ट जांचें')}</Button>
        </div>
        <ErrorBox error={error} />
      </Card>
      {d && (
        <ResultPanel result={d} title={L('What this QR code does', 'यह QR कोड क्या करता है')}>
          <p className="mt-3 text-sm"><span className="text-slate-500">{L('Type', 'प्रकार')}:</span> <strong>{typeLabel[d.type] || d.type}</strong></p>
          <p className="mt-1 break-all rounded bg-slate-100 p-2 font-mono text-xs">{d.payload}</p>
          {d.upi && (
            <dl className="mt-3 grid grid-cols-2 gap-2 text-sm">
              <dt className="text-slate-500">{L('Money goes to', 'पैसा जाएगा')}</dt><dd className="font-semibold">{d.upi.payeeName || '—'} ({d.upi.payeeVpa || '—'})</dd>
              <dt className="text-slate-500">{L('Amount', 'राशि')}</dt><dd className="font-semibold">{d.upi.amount ? `₹${d.upi.amount}` : L('Not filled', 'भरी नहीं')}</dd>
              <dt className="text-slate-500">{L('Note', 'नोट')}</dt><dd>{d.upi.note || '—'}</dd>
            </dl>
          )}
          {d.url && <p className="mt-3 text-sm">{L('Website', 'वेबसाइट')}: <code>{d.url.registeredDomain}</code> {d.url.officialGovernmentDomain && <StatusBadge status="official" />}</p>}
          <Disclaimer meta={res.meta} />
        </ResultPanel>
      )}
    </div>
  )
}

function StampCheck() {
  const { L } = useLang()
  const { caps } = useCapabilities()
  const [file, setFile] = useState(null)
  const [res, setRes] = useState(null)
  const [error, setError] = useState(null)
  const [busy, setBusy] = useState(false)
  const connected = caps?.officialVerification?.stampPaper

  const analyse = async () => {
    if (!file) return setError({ en: 'Choose a photo or PDF of the stamp paper.', hi: 'स्टाम्प पेपर की फ़ोटो या PDF चुनें।' })
    setBusy(true)
    setError(null)
    try {
      setRes(await api.upload('/cyber/document', file))
    } catch (e) {
      setError(e)
    } finally {
      setBusy(false)
    }
  }
  return (
    <div className="space-y-5">
      <Alert tone="unavailable" title={
        <span className="flex flex-wrap items-center gap-2">{L('Official stamp verification', 'आधिकारिक स्टाम्प सत्यापन')}
          <StatusBadge status={connected ? 'ok' : 'not_configured'} label={connected ? undefined : L('Not connected', 'जुड़ा नहीं')} /></span>}>
        {L('LegalEase is not connected to any government or e-stamp verification system, so it CANNOT tell you whether a stamp paper is genuine. Use the steps below and verify with the issuing authority.',
          'LegalEase किसी सरकारी या ई-स्टाम्प सत्यापन प्रणाली से जुड़ा नहीं है, इसलिए यह नहीं बता सकता कि स्टाम्प पेपर असली है। नीचे दिए चरण अपनाएं और जारी करने वाले प्राधिकरण से सत्यापित करें।')}
      </Alert>
      <div className="grid gap-5 lg:grid-cols-2">
        <Card>
          <h2 className="flex items-center gap-2 font-bold"><CheckSquare className="size-5" /> {L('How to verify a stamp paper yourself', 'स्टाम्प पेपर स्वयं कैसे जांचें')}</h2>
          <ol className="mt-3 list-decimal space-y-2 pl-5 text-sm">
            <li>{L('Buy only from a licensed stamp vendor or an authorised e-stamp centre (see the directory).', 'केवल लाइसेंसधारी स्टाम्प विक्रेता या अधिकृत ई-स्टाम्प केंद्र से खरीदें (निर्देशिका देखें)।')}</li>
            <li>{L('For e-stamps, note the unique certificate number printed on it.', 'ई-स्टाम्प पर छपा यूनिक सर्टिफिकेट नंबर नोट करें।')}</li>
            <li>{L('Verify that number on the official verification website named on the certificate. Check the website address first with our', 'उस नंबर को प्रमाण पत्र पर लिखी आधिकारिक सत्यापन वेबसाइट पर जांचें। पहले वेबसाइट का पता हमारे')} <Link className="font-semibold text-brand-700 underline" to="/cyber/website">{L('website checker', 'वेबसाइट जांच')}</Link>{L('.', ' से जांचें।')}</li>
            <li>{L('If it has a QR code, check what the QR opens using the QR tab – it should lead to an official site.', 'अगर QR कोड है, तो QR टैब से देखें कि वह क्या खोलता है – उसे आधिकारिक साइट पर ले जाना चाहिए।')}</li>
            <li>{L('Check that the stamp value, date, and names of both parties are correct.', 'स्टाम्प मूल्य, तारीख और दोनों पक्षों के नाम सही हैं, यह जांचें।')}</li>
            <li>{L('When in doubt, ask the Sub-Registrar office or the issuing treasury.', 'शक होने पर उप-पंजीयक कार्यालय या जारी करने वाले कोषागार से पूछें।')}</li>
          </ol>
        </Card>
        <Card className="space-y-3">
          <h2 className="font-bold">{L('Look for warning signs in a photo or PDF', 'फ़ोटो या PDF में चेतावनी संकेत देखें')}</h2>
          <p className="text-sm text-slate-600">{L('This only finds signs of editing. It is not verification.', 'यह केवल बदलाव के संकेत खोजता है। यह सत्यापन नहीं है।')}</p>
          <FileInput accept="image/*,application/pdf" capture="environment" file={file} onFile={(f) => { setFile(f); setRes(null) }} />
          <ErrorBox error={error} />
          <Button onClick={analyse} loading={busy} className="w-full">{L('Check for warning signs', 'चेतावनी संकेत जांचें')}</Button>
        </Card>
      </div>
      {res && <DocAnalysis data={res.data} meta={res.meta} />}
    </div>
  )
}

export default function Verify() {
  const { L } = useLang()
  const [tab, setTab] = useState('qr')
  return (
    <div>
      <PageHeader icon={Stamp} title={L('Stamp paper & QR verification', 'स्टाम्प पेपर व QR सत्यापन')}
        subtitle={L('Find out what a QR code really does before you scan and pay, and learn how to verify a stamp paper.', 'स्कैन और भुगतान से पहले जानें कि QR कोड असल में क्या करता है, और स्टाम्प पेपर सत्यापित करना सीखें।')} />
      <Tabs value={tab} onChange={setTab} tabs={[{ value: 'qr', label: L('QR code', 'QR कोड'), icon: QrCode }, { value: 'stamp', label: L('Stamp paper', 'स्टाम्प पेपर'), icon: Stamp }]} />
      {tab === 'qr' ? <QRCheck /> : <StampCheck />}
    </div>
  )
}
