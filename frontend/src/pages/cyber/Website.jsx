import { useState } from 'react'
import { Globe, Search } from 'lucide-react'
import { useLang } from '../../context/LangContext.jsx'
import { LinkLookupNote } from "../../components/LinkLookupNote.jsx"
import { api } from '../../lib/api.js'
import { Alert, Button, Card, Disclaimer, ErrorBox, Input, PageHeader } from '../../components/ui.jsx'
import { ResultPanel } from '../../components/ResultPanel.jsx'
import { StatusBadge } from '../../components/StatusBadge.jsx'

export default function Website() {
  const { L } = useLang()
  const [url, setUrl] = useState('')
  const [res, setRes] = useState(null)
  const [error, setError] = useState(null)
  const [busy, setBusy] = useState(false)

  const check = async (e) => {
    e.preventDefault()
    if (url.trim().length < 3) return setError({ en: 'Enter a website address or link.', hi: 'वेबसाइट का पता या लिंक लिखें।' })
    setBusy(true)
    setError(null)
    try {
      setRes(await api.post('/cyber/url', { url: url.trim() }))
    } catch (err) {
      setError(err)
    } finally {
      setBusy(false)
    }
  }
  const d = res?.data
  return (
    <div>
      <PageHeader icon={Globe} title={L('Fake government website checker', 'नकली सरकारी वेबसाइट जांच')}
        subtitle={L('Paste a link. We look at the address only – the website is never opened.', 'लिंक डालें। हम केवल पता देखते हैं – वेबसाइट कभी खोली नहीं जाती।')} />
      <Card className="mb-4">
        <form onSubmit={check} className="flex flex-col gap-3 sm:flex-row">
          <Input value={url} onChange={(e) => setUrl(e.target.value)} placeholder="https://…" aria-label={L('Website link', 'वेबसाइट लिंक')} inputMode="url" autoCapitalize="off" spellCheck={false} />
          <Button type="submit" loading={busy} icon={Search}>{L('Check', 'जांचें')}</Button>
        </form>
        <LinkLookupNote />
        <p className="mt-2 text-xs text-slate-500">{L('Real Indian government sites end in .gov.in or .nic.in. Look at the END of the address, not the beginning.', 'असली भारतीय सरकारी साइटें .gov.in या .nic.in पर खत्म होती हैं। पते का अंत देखें, शुरुआत नहीं।')}</p>
      </Card>
      <ErrorBox error={error} />
      {d && (
        <ResultPanel result={d} title={L('Website check', 'वेबसाइट जांच')}>
          <dl className="mt-4 grid gap-3 text-sm sm:grid-cols-2">
            <div><dt className="text-slate-500">{L('Real domain (what matters)', 'असली डोमेन (यही मायने रखता है)')}</dt><dd className="break-all font-mono font-semibold">{d.registeredDomain || '—'}</dd></div>
            <div><dt className="text-slate-500">{L('Full host', 'पूरा होस्ट')}</dt><dd className="break-all font-mono">{d.host}</dd></div>
            <div><dt className="text-slate-500">{L('Official government domain?', 'आधिकारिक सरकारी डोमेन?')}</dt><dd>{d.officialGovernmentDomain ? <StatusBadge status="official" /> : <StatusBadge status="not_checked" label={L('No – not on the official list', 'नहीं – आधिकारिक सूची में नहीं')} />}</dd></div>
            {d.lookalikeOf && <div><dt className="text-slate-500">{L('Pretends to be', 'नकल करता है')}</dt><dd className="font-semibold text-red-700">{d.lookalikeOf}</dd></div>}
            <div><dt className="text-slate-500">{L('Known-bad list (Safe Browsing)', 'ज्ञात खतरनाक सूची')}</dt><dd><StatusBadge status={{ not_checked: 'not_checked', clean: 'clean', listed: 'dangerous', error: 'error' }[d.safeBrowsing]} label={d.safeBrowsing === 'clean' ? L('Not listed', 'सूची में नहीं') : d.safeBrowsing === 'listed' ? L('Listed as dangerous', 'खतरनाक सूची में') : undefined} /></dd></div>
            <div><dt className="text-slate-500">{L('Domain age', 'डोमेन आयु')}</dt><dd>{d.domainAgeDays != null ? L(`${d.domainAgeDays} days`, `${d.domainAgeDays} दिन`) : <StatusBadge status="not_checked" />}</dd></div>
          </dl>
          {d.officialGovernmentDomain && (
            <Alert tone="info" className="mt-4">{L('The address belongs to an official government domain. Still, never share OTPs or passwords through a link you received in a message.', 'पता आधिकारिक सरकारी डोमेन का है। फिर भी, संदेश में आए लिंक से कभी OTP या पासवर्ड साझा न करें।')}</Alert>
          )}
          <Disclaimer meta={res.meta} />
        </ResultPanel>
      )}
    </div>
  )
}
