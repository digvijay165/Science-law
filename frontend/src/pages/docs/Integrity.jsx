// Three ways to check that a document has not been changed:
//  1. Re-check a file stored in the locker (decrypt + re-hash on the server).
//  2. Compare a copy you have with the locker original.
//  3. Compute the SHA-256 fingerprint of any file inside the browser (nothing is uploaded).
import { useEffect, useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import { Copy, FileCheck2, Fingerprint } from 'lucide-react'
import { useAuth } from '../../context/AuthContext.jsx'
import { useLang } from '../../context/LangContext.jsx'
import { api } from '../../lib/api.js'
import { sha256File } from '../../lib/format.js'
import { Alert, Button, Card, ErrorBox, FileInput, Input, PageHeader, Select, Tabs } from '../../components/ui.jsx'
import { StatusBadge } from '../../components/StatusBadge.jsx'

function Verdict({ r }) {
  const { L } = useLang()
  if (!r) return null
  return (
    <Alert tone={r.intact ? 'success' : 'danger'} title={<span className="flex items-center gap-2">{L('Result', 'परिणाम')} <StatusBadge status={r.intact ? 'intact' : 'changed'} size="lg" /></span>}>
      <p>{r.explanation}</p>
      <dl className="mt-2 space-y-1 break-all font-mono text-xs">
        <div><dt className="inline font-sans text-slate-600">{L('Original', 'मूल')}: </dt><dd className="inline">{r.storedSha256}</dd></div>
        <div><dt className="inline font-sans text-slate-600">{r.providedSha256 ? L('Your copy', 'आपकी कॉपी') : L('Now', 'अभी')}: </dt><dd className="inline">{r.providedSha256 || r.computedSha256}</dd></div>
      </dl>
    </Alert>
  )
}

function LocalHash() {
  const { L } = useLang()
  const [file, setFile] = useState(null)
  const [hash, setHash] = useState('')
  const [expected, setExpected] = useState('')
  const [busy, setBusy] = useState(false)
  const run = async (f) => {
    setFile(f)
    setBusy(true)
    setHash(await sha256File(f))
    setBusy(false)
  }
  const exp = expected.trim().toLowerCase()
  return (
    <Card className="space-y-3">
      <Alert tone="info">{L('Calculated inside your browser. The file is never uploaded.', 'आपके ब्राउज़र में ही गणना होती है। फ़ाइल कभी अपलोड नहीं होती।')}</Alert>
      <FileInput file={file} onFile={run} />
      {busy && <p className="text-sm">{L('Calculating…', 'गणना हो रही है…')}</p>}
      {hash && (
        <div className="space-y-3">
          <div>
            <p className="text-sm font-semibold">SHA-256</p>
            <div className="flex items-center gap-2">
              <code className="flex-1 break-all rounded bg-slate-100 p-2 text-xs">{hash}</code>
              <Button variant="secondary" icon={Copy} aria-label={L('Copy', 'कॉपी')} onClick={() => navigator.clipboard.writeText(hash)} />
            </div>
          </div>
          <label className="block text-sm font-medium">{L('Compare with a fingerprint you were given (optional)', 'दिए गए फ़िंगरप्रिंट से मिलाएं (वैकल्पिक)')}
            <Input className="mt-1 font-mono" value={expected} onChange={(e) => setExpected(e.target.value)} placeholder="e3b0c442…" />
          </label>
          {exp && (exp === hash
            ? <StatusBadge status="intact" size="lg" label={L('Matches exactly', 'पूरी तरह मेल खाता है')} />
            : <StatusBadge status="changed" size="lg" label={L('Does not match', 'मेल नहीं खाता')} />)}
        </div>
      )}
    </Card>
  )
}

export default function Integrity() {
  const { L } = useLang()
  const { user } = useAuth()
  const [params] = useSearchParams()
  const [tab, setTab] = useState(user ? 'stored' : 'local')
  const [docs, setDocs] = useState([])
  const [docId, setDocId] = useState(params.get('doc') || '')
  const [file, setFile] = useState(null)
  const [res, setRes] = useState(null)
  const [error, setError] = useState(null)
  const [busy, setBusy] = useState(false)

  useEffect(() => {
    if (user) api.get('/documents').then((r) => setDocs(r.data)).catch(() => {})
  }, [user])
  useEffect(() => { setRes(null); setError(null) }, [tab, docId])

  const run = async () => {
    if (!docId) return setError({ en: 'Choose a document from your locker.', hi: 'अपने लॉकर से दस्तावेज़ चुनें।' })
    if (tab === 'compare' && !file) return setError({ en: 'Choose the copy to compare.', hi: 'मिलाने के लिए कॉपी चुनें।' })
    setBusy(true)
    setError(null)
    try {
      const r = tab === 'stored' ? await api.get(`/documents/${docId}/integrity`) : await api.upload(`/documents/${docId}/compare`, file)
      setRes(r.data)
    } catch (e) {
      setError(e)
    } finally {
      setBusy(false)
    }
  }

  const tabs = [
    ...(user ? [{ value: 'stored', label: L('Locker file unchanged?', 'लॉकर फ़ाइल अपरिवर्तित?') }, { value: 'compare', label: L('Compare a copy', 'कॉपी मिलाएं') }] : []),
    { value: 'local', label: L('Fingerprint any file', 'किसी भी फ़ाइल का फ़िंगरप्रिंट'), icon: Fingerprint },
  ]
  return (
    <div>
      <PageHeader icon={FileCheck2} title={L('Document integrity verification', 'दस्तावेज़ अखंडता सत्यापन')}
        subtitle={L('A SHA-256 fingerprint changes if even one byte of a file changes. Use it to prove a copy is exactly the same as the original.', 'फ़ाइल का एक भी बाइट बदलने पर SHA-256 फ़िंगरप्रिंट बदल जाता है। इससे साबित करें कि कॉपी मूल के बिल्कुल समान है।')} />
      <Tabs value={tab} onChange={setTab} tabs={tabs} />
      {tab === 'local' ? <LocalHash /> : (
        <div className="grid gap-5 lg:grid-cols-2">
          <Card className="space-y-3">
            <label className="block text-sm font-medium">{L('Document in your locker', 'आपके लॉकर का दस्तावेज़')}
              <Select className="mt-1" value={docId} onChange={(e) => setDocId(e.target.value)} placeholder={L('Choose…', 'चुनें…')} options={docs.map((d) => ({ value: d.id, label: d.originalName }))} />
            </label>
            {tab === 'compare' && <FileInput file={file} onFile={setFile} hint={L('The copy is compared and then discarded.', 'कॉपी की तुलना के बाद उसे हटा दिया जाता है।')} />}
            <ErrorBox error={error} />
            <Button onClick={run} loading={busy} icon={FileCheck2} className="w-full">{tab === 'stored' ? L('Check now', 'अभी जांचें') : L('Compare', 'मिलाएं')}</Button>
            <p className="text-xs text-slate-500">{L('A different fingerprint only shows the files are not identical. It does not say which one is genuine.', 'अलग फ़िंगरप्रिंट केवल बताता है कि फ़ाइलें समान नहीं हैं। यह नहीं बताता कि कौन सी असली है।')}</p>
          </Card>
          <div><Verdict r={res} /></div>
        </div>
      )}
    </div>
  )
}
