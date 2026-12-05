import { useEffect, useRef, useState } from 'react'
import { Link } from 'react-router-dom'
import { Bot, Send, User } from 'lucide-react'
import { useLang } from '../context/LangContext.jsx'
import { useCapabilities } from '../context/CapabilitiesContext.jsx'
import { api } from '../lib/api.js'
import { quickHelp } from '../lib/quickhelp.js'
import { Alert, Button, Card, ErrorBox, PageHeader, Textarea, cx } from '../components/ui.jsx'
import { ConsentBox } from '../components/ConsentBox.jsx'
import { here } from '../lib/site.js'

// Shared by the text and voice assistants: AI if available, otherwise keyword quick help.
export function useAsk() {
  const { lang } = useLang()
  const { caps } = useCapabilities()
  const ai = caps?.ai?.text
  return async (question, consent) => {
    if (ai?.available) {
      const r = await api.post('/assistant/ask', { question, lang, consentExternal: !!consent })
      return { text: r.data.answer, source: 'ai', provider: r.data.provider, masked: r.data.maskedBeforeSending, disclaimer: r.meta?.disclaimer }
    }
    const q = quickHelp(question)
    return { text: lang === 'hi' ? q.hi : q.en, source: 'quick', to: q.to }
  }
}

export function AIStatusNote() {
  const { L } = useLang()
  const { caps } = useCapabilities()
  const ai = caps?.ai?.text
  if (!caps) return null
  if (ai.available) {
    return (
      <Alert tone={ai.local ? 'success' : 'warning'} title={ai.local ? here(L, ['AI runs on this computer', 'AI इसी कंप्यूटर पर चलता है'], ['AI runs on the LegalEase server', 'AI LegalEase सर्वर पर चलता है']) : L('AI uses an online service', 'AI एक ऑनलाइन सेवा का उपयोग करता है')}>
        {ai.local ? here(L, ['Your questions do not leave this computer.', 'आपके सवाल इस कंप्यूटर से बाहर नहीं जाते।'], ['Your questions are answered on the LegalEase server and not sent to any other AI company.', 'आपके सवालों का जवाब LegalEase सर्वर पर दिया जाता है, किसी और AI कंपनी को नहीं भेजा जाता।']) : L('You will be asked before anything is sent. Personal numbers are hidden first.', 'कुछ भी भेजने से पहले आपसे पूछा जाएगा। निजी नंबर पहले छिपाए जाते हैं।')}
      </Alert>
    )
  }
  return (
    <Alert tone="unavailable" title={ai.blocked ? L('The AI service is blocked by settings', 'AI सेवा सेटिंग से बंद है') : here(L, ['AI is not set up on this computer', 'इस कंप्यूटर पर AI चालू नहीं है'], ['AI is not set up on this server', 'इस सर्वर पर AI चालू नहीं है'])}>
      {L('You can still use Quick help: it matches keywords and takes you to the right page. An administrator can turn on AI in Admin → AI settings.',
        'आप फिर भी त्वरित मदद इस्तेमाल कर सकते हैं: यह शब्द पहचानकर सही पेज पर ले जाती है। एडमिन, एडमिन → AI सेटिंग्स में AI चालू कर सकते हैं।')}
    </Alert>
  )
}

export function Answer({ m }) {
  const { L, pickMsg } = useLang()
  return (
    <div>
      <p className="whitespace-pre-wrap">{m.text}</p>
      {m.to && <Link to={m.to} className="mt-2 inline-block font-semibold text-brand-700 underline">{L('Open this page', 'यह पेज खोलें')} →</Link>}
      <p className="mt-2 text-xs text-slate-500">
        {m.source === 'ai' ? `${L('AI answer', 'AI जवाब')} (${m.provider})` : L('Quick help (no AI)', 'त्वरित मदद (बिना AI)')}
        {m.masked?.length > 0 && ` · ${L('hidden before sending', 'भेजने से पहले छिपाया')}: ${m.masked.join(', ')}`}
      </p>
      {m.disclaimer && <p className="mt-1 text-xs text-slate-500">{pickMsg(m.disclaimer)}</p>}
    </div>
  )
}

export default function Assistant() {
  const { L } = useLang()
  const { caps } = useCapabilities()
  const ask = useAsk()
  const [msgs, setMsgs] = useState([])
  const [q, setQ] = useState('')
  const [consent, setConsent] = useState(false)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState(null)
  const end = useRef(null)
  const ai = caps?.ai?.text
  const needConsent = ai?.available && ai?.needsConsent

  useEffect(() => end.current?.scrollIntoView({ behavior: 'smooth', block: 'end' }), [msgs])

  const send = async (e) => {
    e.preventDefault()
    const text = q.trim()
    if (text.length < 5) return setError({ en: 'Please write at least 5 characters.', hi: 'कृपया कम से कम 5 अक्षर लिखें।' })
    if (needConsent && !consent) return setError({ en: 'Tick the box to agree before using the online AI service.', hi: 'ऑनलाइन AI सेवा उपयोग करने से पहले सहमति बॉक्स पर टिक करें।' })
    setError(null)
    setMsgs((m) => [...m, { role: 'user', text }])
    setQ('')
    setBusy(true)
    try {
      const a = await ask(text, consent)
      setMsgs((m) => [...m, { role: 'bot', ...a }])
    } catch (err) {
      setError(err)
    } finally {
      setBusy(false)
    }
  }

  return (
    <div>
      <PageHeader icon={Bot} title={L('AI legal assistant', 'AI कानूनी सहायक')}
        subtitle={L('Ask about certificates, schemes, documents or scams. General information only – not legal advice.', 'प्रमाण पत्र, योजनाओं, दस्तावेज़ों या ठगी के बारे में पूछें। केवल सामान्य जानकारी – कानूनी सलाह नहीं।')} />
      <div className="mb-4"><AIStatusNote /></div>
      <Card className="flex min-h-[420px] flex-col">
        <div className="flex-1 space-y-4 overflow-y-auto" aria-live="polite">
          {msgs.length === 0 && (
            <div className="text-sm text-slate-600">
              <p className="font-medium">{L('Try asking:', 'ऐसे पूछें:')}</p>
              <ul className="mt-2 flex flex-wrap gap-2">
                {[L('How do I get an income certificate?', 'आय प्रमाण पत्र कैसे बनवाएं?'), L('Someone asked for my OTP on a call', 'कॉल पर किसी ने मेरा OTP मांगा'), L('Which scholarship can I get?', 'मुझे कौन सी छात्रवृत्ति मिल सकती है?')].map((s) => (
                  <li key={s}><button className="rounded-full border border-slate-300 px-3 py-1.5 hover:bg-slate-50" onClick={() => setQ(s)}>{s}</button></li>
                ))}
              </ul>
            </div>
          )}
          {msgs.map((m, i) => (
            <div key={i} className={cx('flex gap-3', m.role === 'user' && 'flex-row-reverse')}>
              <span className={cx('flex size-8 shrink-0 items-center justify-center rounded-full', m.role === 'user' ? 'bg-slate-200' : 'bg-brand-100 text-brand-700')}>
                {m.role === 'user' ? <User className="size-4" /> : <Bot className="size-4" />}
              </span>
              <div className={cx('max-w-[85%] rounded-xl px-4 py-3 text-sm', m.role === 'user' ? 'bg-brand-600 text-white' : 'bg-slate-100 text-slate-900')}>
                {m.role === 'user' ? m.text : <Answer m={m} />}
              </div>
            </div>
          ))}
          {busy && <p className="text-sm text-slate-500">{L('Thinking…', 'सोच रहा है…')}</p>}
          <div ref={end} />
        </div>
        <form onSubmit={send} className="mt-4 space-y-3 border-t border-slate-200 pt-4">
          {needConsent && <ConsentBox provider={ai.provider} checked={consent} onChange={setConsent} />}
          <ErrorBox error={error} />
          <div className="flex gap-2">
            <Textarea rows={2} maxLength={2000} value={q} onChange={(e) => setQ(e.target.value)} placeholder={L('Type your question…', 'अपना सवाल लिखें…')} aria-label={L('Your question', 'आपका सवाल')}
              onKeyDown={(e) => { if (e.key === 'Enter' && !e.shiftKey) { e.preventDefault(); send(e) } }} />
            <Button type="submit" loading={busy} icon={Send} aria-label={L('Send', 'भेजें')} className="self-end" />
          </div>
          <p className="text-xs text-slate-500">{L('Do not type full Aadhaar, PAN, bank or OTP numbers. They are hidden automatically, but it is safer not to share them.', 'पूरा आधार, PAN, बैंक या OTP नंबर न लिखें। ये अपने आप छिप जाते हैं, पर साझा न करना ही सुरक्षित है।')}</p>
        </form>
      </Card>
    </div>
  )
}
