import { useState } from 'react'
import { Link } from 'react-router-dom'
import { Bug, FileSearch, Globe, MessageSquareWarning, PhoneCall, Search, Shield, Stamp, EyeOff } from 'lucide-react'
import { useLang } from '../../context/LangContext.jsx'
import { LinkLookupNote } from "../../components/LinkLookupNote.jsx"
import { useCapabilities } from '../../context/CapabilitiesContext.jsx'
import { api } from '../../lib/api.js'
import { Button, Card, Disclaimer, ErrorBox, ExternalLink, PageHeader, Textarea } from '../../components/ui.jsx'
import { ResultPanel } from '../../components/ResultPanel.jsx'
import { StatusBadge } from '../../components/StatusBadge.jsx'
import { ConsentBox } from '../../components/ConsentBox.jsx'
import { here } from '../../lib/site.js'

const TOOLS = [
  { to: '/cyber/website', icon: Globe, en: 'Fake website check', hi: 'नकली वेबसाइट जांच', den: 'Is this link an official government site?', dhi: 'क्या यह लिंक आधिकारिक सरकारी साइट है?' },
  { to: '/verify', icon: Stamp, en: 'Stamp & QR check', hi: 'स्टाम्प व QR जांच', den: 'What does this QR code really do?', dhi: 'यह QR कोड असल में क्या करता है?' },
  { to: '/cyber/document', icon: FileSearch, en: 'Fake document check', hi: 'नकली दस्तावेज़ जांच', den: 'Signs of editing in a photo or PDF.', dhi: 'फ़ोटो या PDF में बदलाव के संकेत।' },
  { to: '/cyber/malware', icon: Bug, en: 'Malware scan', hi: 'मैलवेयर स्कैन', den: 'Scan a file with ClamAV before opening.', dhi: 'खोलने से पहले फ़ाइल को ClamAV से स्कैन करें।' },
  { to: '/cyber/redact', icon: EyeOff, en: 'Hide personal info', hi: 'निजी जानकारी छिपाएं', den: 'Mask Aadhaar, PAN and phone numbers before sharing.', dhi: 'साझा करने से पहले आधार, PAN, फ़ोन नंबर छिपाएं।' },
]

export default function CyberHome() {
  const { L, pickMsg } = useLang()
  const { caps } = useCapabilities()
  const [text, setText] = useState('')
  const [useAi, setUseAi] = useState(false)
  const [consent, setConsent] = useState(false)
  const [res, setRes] = useState(null)
  const [error, setError] = useState(null)
  const [busy, setBusy] = useState(false)
  const ai = caps?.ai?.text

  const check = async (e) => {
    e.preventDefault()
    if (text.trim().length < 3) return setError({ en: 'Paste the message you received.', hi: 'जो संदेश आया है उसे यहाँ डालें।' })
    if (useAi && ai?.needsConsent && !consent) return setError({ en: 'Tick the box to agree to the online AI service, or turn off the AI opinion.', hi: 'ऑनलाइन AI सेवा के लिए सहमति दें, या AI राय बंद करें।' })
    setBusy(true)
    setError(null)
    try {
      setRes(await api.post('/cyber/message', { text, useAi: useAi && !!ai?.available, consentExternal: consent }))
    } catch (err) {
      setError(err)
    } finally {
      setBusy(false)
    }
  }

  return (
    <div>
      <PageHeader icon={Shield} title={L('CyberShield', 'साइबर शील्ड')}
        subtitle={here(L, ['Check suspicious messages, links, QR codes and files before you act. Checks run on this computer.', 'कुछ करने से पहले संदिग्ध संदेश, लिंक, QR कोड और फ़ाइलें जांचें। जांच इसी कंप्यूटर पर होती है।'], ['Check suspicious messages, links, QR codes and files before you act. Checks run on the LegalEase server.', 'कुछ करने से पहले संदिग्ध संदेश, लिंक, QR कोड और फ़ाइलें जांचें। जांच LegalEase सर्वर पर होती है।'])} />

      <div className="grid gap-5 lg:grid-cols-5">
        <div className="space-y-4 lg:col-span-3">
          <Card>
            <h2 className="flex items-center gap-2 font-bold"><MessageSquareWarning className="size-5" /> {L('Check a message', 'संदेश जांचें')}</h2>
            <form onSubmit={check} className="mt-3 space-y-3">
              <Textarea rows={5} maxLength={5000} value={text} onChange={(e) => setText(e.target.value)} aria-label={L('Message text', 'संदेश')}
                placeholder={L('Paste the SMS, WhatsApp message or email here…', 'SMS, WhatsApp संदेश या ईमेल यहाँ चिपकाएं…')} />
              {ai?.available && (
                <label className="flex items-center gap-2 text-sm">
                  <input type="checkbox" className="size-5" checked={useAi} onChange={(e) => setUseAi(e.target.checked)} /> {L('Also ask AI for an explanation', 'AI से व्याख्या भी लें')}
                </label>
              )}
              {useAi && ai?.needsConsent && <ConsentBox provider={ai.provider} checked={consent} onChange={setConsent} />}
              <ErrorBox error={error} />
              <Button type="submit" loading={busy} icon={Search}>{L('Check message', 'संदेश जांचें')}</Button>
            </form>
            <LinkLookupNote />
          </Card>
          {res && (
            <ResultPanel result={res.data}>
              {res.data.links?.length > 0 && (
                <div className="mt-4">
                  <h3 className="text-sm font-semibold text-slate-700">{L('Links in the message (not opened)', 'संदेश में लिंक (खोले नहीं गए)')}</h3>
                  <ul className="mt-1 space-y-1">
                    {res.data.links.map((l) => (
                      <li key={l.input} className="flex flex-wrap items-center gap-2 text-sm">
                        <code className="break-all rounded bg-slate-100 px-1.5 py-0.5">{l.host}</code>
                        <StatusBadge status={l.officialGovernmentDomain ? 'official' : l.verdict} />
                      </li>
                    ))}
                  </ul>
                </div>
              )}
              {res.data.ai && (
                <div className="mt-4 rounded-lg bg-slate-100 p-3 text-sm">
                  <p className="font-semibold">{L('AI opinion', 'AI राय')}</p>
                  {res.data.ai.skipped ? <p>{L('Skipped: consent needed.', 'छोड़ा गया: सहमति ज़रूरी।')}</p> : <p>{res.data.ai.summary}</p>}
                </div>
              )}
              <Disclaimer meta={res.meta} />
            </ResultPanel>
          )}
        </div>

        <div className="space-y-4 lg:col-span-2">
          <Card className="border-red-200 bg-red-50">
            <h2 className="flex items-center gap-2 font-bold text-red-900"><PhoneCall className="size-5" /> {L('Lost money? Act fast', 'पैसे गए? तुरंत कार्रवाई करें')}</h2>
            <ol className="mt-2 list-decimal space-y-1 pl-5 text-sm text-red-900">
              <li>{L('Call 1930 (National Cyber Crime Helpline).', '1930 पर कॉल करें (राष्ट्रीय साइबर अपराध हेल्पलाइन)।')}</li>
              <li>{L('Report at', 'यहाँ शिकायत करें')} <ExternalLink href="https://cybercrime.gov.in" /></li>
              <li>{L('Call your bank to block the card or account.', 'कार्ड या खाता ब्लॉक कराने के लिए बैंक को कॉल करें।')}</li>
            </ol>
          </Card>
          <ul className="grid gap-2">
            {TOOLS.map((t) => (
              <li key={t.to}>
                <Link to={t.to} className="flex gap-3 rounded-xl border border-slate-200 bg-white p-3 hover:border-brand-600">
                  <t.icon className="size-6 shrink-0 text-brand-600" aria-hidden />
                  <span><span className="block font-semibold">{L(t.en, t.hi)}</span><span className="text-sm text-slate-600">{L(t.den, t.dhi)}</span></span>
                </Link>
              </li>
            ))}
          </ul>
          {caps && (
            <Card>
              <h2 className="text-sm font-bold">{here(L, ['Checks available on this computer', 'इस कंप्यूटर पर उपलब्ध जांच'], ['Checks available on this server', 'इस सर्वर पर उपलब्ध जांच'])}</h2>
              <ul className="mt-2 space-y-1.5 text-sm">
                <li className="flex justify-between">{L('Message & link rules', 'संदेश व लिंक नियम')} <StatusBadge status="ok" /></li>
                <li className="flex justify-between">{L('Virus scanner (ClamAV)', 'वायरस स्कैनर (ClamAV)')} <StatusBadge status={caps.malwareScan} /></li>
                <li className="flex justify-between">{L('Known-bad link list', 'ज्ञात खतरनाक लिंक सूची')} <StatusBadge status={caps.safeBrowsing ? 'ok' : 'not_configured'} /></li>
                <li className="flex justify-between">{L('Domain age lookup', 'डोमेन आयु जांच')} <StatusBadge status={caps.domainAge ? 'ok' : 'not_configured'} /></li>
              </ul>
            </Card>
          )}
          <p className="text-xs text-slate-500">{pickMsg({ en: 'Only a masked copy of what you check is kept, for statistics.', hi: 'जांची गई जानकारी की केवल छिपाई हुई कॉपी आंकड़ों के लिए रखी जाती है।' })}</p>
        </div>
      </div>
    </div>
  )
}
