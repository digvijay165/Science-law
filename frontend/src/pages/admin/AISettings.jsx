// Central AI configuration. API keys are WRITE-ONLY here: the backend never sends a key
// back, it only says whether one is set. Leave a key field empty to keep the saved key.
import { useEffect, useState } from 'react'
import { FlaskConical, KeyRound, RotateCcw, Save } from 'lucide-react'
import { useLang } from '../../context/LangContext.jsx'
import { useCapabilities } from '../../context/CapabilitiesContext.jsx'
import { api } from '../../lib/api.js'
import { rules, validate } from '../../lib/validate.js'
import { Alert, Button, Card, ErrorBox, Field, Input, Select, Spinner } from '../../components/ui.jsx'
import { StatusBadge } from '../../components/StatusBadge.jsx'
import { aiState } from './Overview.jsx'

const NO_KEYS = { apiKey: '', sttApiKey: '', clearApi: false, clearStt: false }
const isLocalUrl = (u) => /^https?:\/\/(127\.0\.0\.1|localhost|\[::1\])(:|\/|$)/i.test(u || '')

function KeyField({ label, isSet, value, onChange, onClear, cleared, error }) {
  const { L } = useLang()
  const hint = cleared
    ? L('Will be removed when you save.', 'सेव करने पर हटा दी जाएगी।')
    : isSet ? L('A key is saved. Leave empty to keep it.', 'Key सेव है। रखने के लिए खाली छोड़ें।') : L('No key saved.', 'कोई key सेव नहीं।')
  return (
    <Field label={label} hint={hint} error={error}>
      {(id) => (
        <div className="flex gap-2">
          <Input id={id} type="password" autoComplete="new-password" value={value} onChange={(e) => onChange(e.target.value)}
            placeholder={isSet && !cleared ? L('•••••••• (saved)', '•••••••• (सेव)') : ''} />
          {isSet && !cleared && <Button type="button" variant="secondary" onClick={onClear}>{L('Remove', 'हटाएं')}</Button>}
        </div>
      )}
    </Field>
  )
}

export default function AISettings() {
  const { L, pickMsg } = useLang()
  const { reload: reloadCaps } = useCapabilities()
  const [v, setV] = useState(null)
  const [f, setF] = useState(null)
  const [keys, setKeys] = useState(NO_KEYS)
  const [errors, setErrors] = useState({})
  const [error, setError] = useState(null)
  const [busy, setBusy] = useState('')
  const [saved, setSaved] = useState(false)
  const [test, setTest] = useState(null)

  const load = () => api.get('/admin/ai-settings').then((r) => {
    setV(r.data)
    setF(r.data.settings)
    setKeys(NO_KEYS)
  }).catch(setError)
  useEffect(() => { load() }, [])
  if (!f) return error ? <ErrorBox error={error} onRetry={load} /> : <Spinner />

  const set = (k) => (e) => {
    setSaved(false)
    setF({ ...f, [k]: e.target.type === 'checkbox' ? e.target.checked : e.target.value })
  }
  const help = (id) => v.providers.find((p) => p.id === id)
  const external = f.provider === 'gemini' || (f.provider === 'openai_compat' && f.baseUrl && !isLocalUrl(f.baseUrl))

  const save = async (e) => {
    e.preventDefault()
    const schema = { model: [rules.max(100)], baseUrl: [rules.url], sttBaseUrl: [rules.url], ttsBaseUrl: [rules.url] }
    if (f.provider === 'ollama' || f.provider === 'openai_compat') schema.baseUrl = [rules.required, rules.url]
    if (f.provider !== 'noop') schema.model = [rules.required, rules.max(100)]
    if (f.sttProvider === 'whisper') schema.sttBaseUrl = [rules.required, rules.url]
    if (f.ttsProvider === 'piper') schema.ttsBaseUrl = [rules.required, rules.url]
    const errs = validate(schema, f)
    if (f.provider === 'gemini' && (!v.apiKeySet || keys.clearApi) && !keys.apiKey) errs.apiKey = ['Gemini needs an API key.', 'Gemini के लिए API key चाहिए।']
    setErrors(errs)
    if (Object.keys(errs).length) return
    const body = { ...f }
    if (keys.apiKey) body.apiKey = keys.apiKey
    else if (keys.clearApi) body.apiKey = ''
    if (keys.sttApiKey) body.sttApiKey = keys.sttApiKey
    else if (keys.clearStt) body.sttApiKey = ''
    setBusy('save')
    setError(null)
    setTest(null)
    try {
      await api.put('/admin/ai-settings', body)
      await load()
      reloadCaps()
      setSaved(true)
    } catch (err) {
      setError(err)
    } finally {
      setBusy('')
    }
  }
  const runTest = async () => {
    setBusy('test')
    setTest(null)
    setError(null)
    try {
      setTest((await api.post('/admin/ai-settings/test')).data)
    } catch (err) {
      setError(err)
    } finally {
      setBusy('')
    }
  }
  const reset = async () => {
    if (!confirm(L('Remove dashboard settings and go back to the values in backend .env?', 'डैशबोर्ड सेटिंग हटाकर backend .env के मान पर लौटें?'))) return
    setBusy('reset')
    try {
      await api.del('/admin/ai-settings')
      await load()
      reloadCaps()
    } catch (err) {
      setError(err)
    } finally {
      setBusy('')
    }
  }
  const msg = (k) => errors[k] && L(...errors[k])
  const st = v.status
  const testLabel = { text: L('Text assistant', 'टेक्स्ट सहायक'), speechToText: L('Speech-to-text', 'आवाज़ से टेक्स्ट'), textToSpeech: L('Text-to-speech', 'टेक्स्ट से आवाज़') }

  return (
    <form onSubmit={save} noValidate className="grid gap-5 lg:grid-cols-3">
      <div className="space-y-5 lg:col-span-2">
        <Alert tone="info" title={L('Keys stay on the server', 'Key सर्वर पर ही रहती हैं')}>
          {L('API keys are encrypted in the local database and are never sent back to any browser – not even to admins. All non-AI features keep working with AI turned off.', 'API key स्थानीय डेटाबेस में एन्क्रिप्ट रहती हैं और किसी ब्राउज़र को वापस नहीं भेजी जातीं – एडमिन को भी नहीं। AI बंद होने पर भी बाकी सुविधाएं चलती हैं।')}
        </Alert>

        <Card className="space-y-3">
          <h2 className="font-bold">{L('Text assistant', 'टेक्स्ट सहायक')}</h2>
          <Field label={L('Provider', 'प्रदाता')}>
            {(id) => <Select id={id} value={f.provider} onChange={set('provider')}
              options={[
                { value: 'noop', label: L('Off', 'बंद') },
                { value: 'ollama', label: L('Ollama (local)', 'Ollama (स्थानीय)') },
                { value: 'gemini', label: L('Google Gemini (cloud)', 'Google Gemini (क्लाउड)') },
                { value: 'openai_compat', label: L('OpenAI-compatible server', 'OpenAI-संगत सर्वर') },
              ]} />}
          </Field>
          {help(f.provider) && <p className="text-sm text-slate-600">{pickMsg(help(f.provider))}</p>}
          {f.provider !== 'noop' && (
            <div className="grid gap-3 sm:grid-cols-2">
              <Field label={L('Model', 'मॉडल')} required error={msg('model')}>
                {(id) => <Input id={id} value={f.model} onChange={set('model')} placeholder={f.provider === 'gemini' ? 'gemini-2.5-flash' : 'llama3.2'} />}
              </Field>
              {f.provider !== 'gemini' && (
                <Field label="Base URL" required error={msg('baseUrl')}>
                  {(id) => <Input id={id} value={f.baseUrl} onChange={set('baseUrl')} placeholder={f.provider === 'ollama' ? 'http://127.0.0.1:11434' : 'http://127.0.0.1:1234/v1'} />}
                </Field>
              )}
            </div>
          )}
          {(f.provider === 'gemini' || f.provider === 'openai_compat') && (
            <KeyField label={L('API key', 'API key')} isSet={v.apiKeySet} value={keys.apiKey} cleared={keys.clearApi} error={msg('apiKey')}
              onChange={(k) => setKeys({ ...keys, apiKey: k, clearApi: false })}
              onClear={() => setKeys({ ...keys, apiKey: '', clearApi: true })} />
          )}
          <label className="flex items-start gap-2 rounded-lg border border-amber-300 bg-amber-50 p-3 text-sm">
            <input type="checkbox" className="mt-1 size-4" checked={f.allowExternal} onChange={set('allowExternal')} />
            <span>
              <b>{L('Allow services outside this computer', 'इस कंप्यूटर से बाहर की सेवाओं की अनुमति दें')}</b><br />
              {L('Even when allowed, each user must agree before their (masked) text is sent. Aadhaar, PAN, phone numbers and emails are masked first.', 'अनुमति होने पर भी हर उपयोगकर्ता को भेजने से पहले सहमति देनी होगी। आधार, PAN, फ़ोन नंबर और ईमेल पहले छिपाए जाते हैं।')}
            </span>
          </label>
          {external && !f.allowExternal && (
            <Alert tone="warning">{L('This provider is outside this computer. It stays blocked until you allow external services.', 'यह प्रदाता इस कंप्यूटर से बाहर है। बाहरी सेवाओं की अनुमति देने तक यह बंद रहेगा।')}</Alert>
          )}
        </Card>

        <Card className="space-y-3">
          <h2 className="font-bold">{L('Voice', 'आवाज़')}</h2>
          <div className="grid gap-3 sm:grid-cols-2">
            <Field label={L('Speech-to-text', 'आवाज़ से टेक्स्ट')}>
              {(id) => <Select id={id} value={f.sttProvider} onChange={set('sttProvider')}
                options={[{ value: 'none', label: L('Off (browser speech if the user agrees)', 'बंद (सहमति पर ब्राउज़र)') }, { value: 'whisper', label: 'Whisper' }]} />}
            </Field>
            <Field label={L('Text-to-speech', 'टेक्स्ट से आवाज़')}>
              {(id) => <Select id={id} value={f.ttsProvider} onChange={set('ttsProvider')}
                options={[{ value: 'none', label: L("Browser's own voice", 'ब्राउज़र की आवाज़') }, { value: 'piper', label: 'Piper' }]} />}
            </Field>
          </div>
          {f.sttProvider === 'whisper' && (
            <div className="grid gap-3 sm:grid-cols-2">
              <Field label="Whisper URL" required error={msg('sttBaseUrl')}>
                {(id) => <Input id={id} value={f.sttBaseUrl} onChange={set('sttBaseUrl')} placeholder="http://127.0.0.1:8000/v1" />}
              </Field>
              <Field label={L('Model', 'मॉडल')}>
                {(id) => <Input id={id} value={f.sttModel} onChange={set('sttModel')} placeholder="Systran/faster-whisper-small" />}
              </Field>
              <div className="sm:col-span-2">
                <KeyField label={L('Whisper API key (only if your server needs one)', 'Whisper API key (केवल ज़रूरत हो तो)')} isSet={v.sttApiKeySet} value={keys.sttApiKey} cleared={keys.clearStt}
                  onChange={(k) => setKeys({ ...keys, sttApiKey: k, clearStt: false })}
                  onClear={() => setKeys({ ...keys, sttApiKey: '', clearStt: true })} />
              </div>
            </div>
          )}
          {f.ttsProvider === 'piper' && (
            <div className="grid gap-3 sm:grid-cols-3">
              <Field label="Piper URL" required error={msg('ttsBaseUrl')}>
                {(id) => <Input id={id} value={f.ttsBaseUrl} onChange={set('ttsBaseUrl')} placeholder="http://127.0.0.1:5000" />}
              </Field>
              <Field label={L('English voice', 'अंग्रेज़ी आवाज़')}>
                {(id) => <Input id={id} value={f.ttsVoiceEn} onChange={set('ttsVoiceEn')} placeholder="en_US-lessac-medium" />}
              </Field>
              <Field label={L('Hindi voice', 'हिंदी आवाज़')}>
                {(id) => <Input id={id} value={f.ttsVoiceHi} onChange={set('ttsVoiceHi')} placeholder="hi_IN-pratham-medium" />}
              </Field>
            </div>
          )}
        </Card>

        <ErrorBox error={error} />
        {saved && <Alert tone="success">{L('Saved and applied. No restart needed.', 'सेव और लागू हो गया। रीस्टार्ट की ज़रूरत नहीं।')}</Alert>}
        <div className="flex flex-wrap gap-2">
          <Button type="submit" icon={Save} loading={busy === 'save'}>{L('Save settings', 'सेटिंग सेव करें')}</Button>
          <Button type="button" variant="secondary" icon={FlaskConical} loading={busy === 'test'} onClick={runTest}>{L('Test saved settings', 'सेव सेटिंग जांचें')}</Button>
          {v.source === 'dashboard' && (
            <Button type="button" variant="secondary" icon={RotateCcw} loading={busy === 'reset'} onClick={reset}>{L('Use .env values', '.env मान इस्तेमाल करें')}</Button>
          )}
        </div>
      </div>

      <div className="space-y-4">
        <Card>
          <h2 className="flex items-center gap-2 font-bold"><KeyRound className="size-5" aria-hidden /> {L('Current status', 'वर्तमान स्थिति')}</h2>
          <p className="mt-1 text-xs text-slate-500">
            {v.source === 'dashboard' ? L('Using settings saved in this dashboard.', 'डैशबोर्ड में सेव सेटिंग इस्तेमाल हो रही है।') : L('Using values from backend .env.', 'backend .env के मान इस्तेमाल हो रहे हैं।')}
          </p>
          <ul className="mt-3 space-y-2 text-sm">
            {[['text', st.text], ['speechToText', st.speechToText], ['textToSpeech', st.textToSpeech]].map(([k, p]) => (
              <li key={k} className="flex items-center justify-between gap-2">
                <span>{testLabel[k]} <span className="text-xs text-slate-500">({p.provider}{p.available ? (p.local ? ', ' + L('local', 'स्थानीय') : ', ' + L('external', 'बाहरी')) : ''})</span></span>
                <StatusBadge status={aiState(p)} />
              </li>
            ))}
          </ul>
        </Card>
        {test && (
          <Card>
            <h2 className="font-bold">{L('Test result', 'जांच परिणाम')}</h2>
            <ul className="mt-2 space-y-2 text-sm">
              {Object.entries(test).map(([k, t]) => (
                <li key={k}>
                  <div className="flex items-center justify-between gap-2"><span className="font-medium">{testLabel[k] || k}</span><StatusBadge status={t.ok ? 'ok' : 'failed'} label={t.ok ? L('Working', 'चालू') : L('Not working', 'नहीं चल रहा')} /></div>
                  <p className="break-words text-xs text-slate-600">{t.error || t.note || t.reply || (t.bytes ? `${t.bytes} bytes` : '')}{t.ms ? ` · ${t.ms} ms` : ''}</p>
                </li>
              ))}
            </ul>
          </Card>
        )}
      </div>
    </form>
  )
}
