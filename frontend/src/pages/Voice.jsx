// Voice assistant.
// Speech-to-text, in order of preference:
//   1. the backend Whisper server (if an admin configured one) – private when it runs locally;
//   2. the browser's own speech recognition – in Chrome/Edge this sends audio to Google/Microsoft,
//      so the user must agree first;
//   3. typing (always available).
// Text-to-speech: the backend Piper server if configured, otherwise the browser's built-in voices.
import { useEffect, useRef, useState } from 'react'
import { Keyboard, Mic, Square, Volume2, VolumeX } from 'lucide-react'
import { useLang } from '../context/LangContext.jsx'
import { useCapabilities } from '../context/CapabilitiesContext.jsx'
import { api } from '../lib/api.js'
import { Alert, Button, Card, ErrorBox, PageHeader, Select, Textarea, cx } from '../components/ui.jsx'
import { ConsentBox } from '../components/ConsentBox.jsx'
import { StatusBadge } from '../components/StatusBadge.jsx'
import { AIStatusNote, Answer, useAsk } from './Assistant.jsx'

const BrowserSR = typeof window !== 'undefined' ? window.SpeechRecognition || window.webkitSpeechRecognition : null
const LOCALE = { hi: 'hi-IN', en: 'en-IN' }

function pickVoice(lang) {
  const voices = window.speechSynthesis?.getVoices() || []
  const want = voices.filter((v) => v.lang?.toLowerCase().startsWith(lang))
  return want.find((v) => v.localService) || want[0] || null
}

export default function Voice() {
  const { L, lang: uiLang } = useLang()
  const { caps } = useCapabilities()
  const ask = useAsk()
  const [lang, setLang] = useState(uiLang)
  const [transcript, setTranscript] = useState('')
  const [answer, setAnswer] = useState(null)
  const [recording, setRecording] = useState(false)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState(null)
  const [consentSTT, setConsentSTT] = useState(false)
  const [consentAI, setConsentAI] = useState(false)
  const [autoSpeak, setAutoSpeak] = useState(true)
  const [speaking, setSpeaking] = useState(false)
  const [voicesReady, setVoicesReady] = useState(0)
  const recRef = useRef(null)
  const audioRef = useRef(null)

  const stt = caps?.ai?.speechToText
  const tts = caps?.ai?.textToSpeech
  const ai = caps?.ai?.text
  const mode = stt?.available ? 'server' : BrowserSR ? 'browser' : 'none'
  const sttNeedsConsent = (mode === 'server' && stt?.needsConsent) || mode === 'browser'
  const browserVoice = typeof window !== 'undefined' && window.speechSynthesis ? pickVoice(lang) : null

  useEffect(() => {
    if (!window.speechSynthesis) return
    const fn = () => setVoicesReady((n) => n + 1)
    window.speechSynthesis.addEventListener?.('voiceschanged', fn)
    return () => window.speechSynthesis.removeEventListener?.('voiceschanged', fn)
  }, [])
  useEffect(() => () => stopSpeaking(), [])

  const stopSpeaking = () => {
    window.speechSynthesis?.cancel()
    audioRef.current?.pause()
    setSpeaking(false)
  }

  const speak = async (text) => {
    stopSpeaking()
    if (!text) return
    try {
      if (tts?.available) {
        const blob = await api.blob('/voice/speak', { text: text.slice(0, 1500), lang, consentExternal: true })
        const a = new Audio(URL.createObjectURL(blob))
        audioRef.current = a
        a.onended = () => setSpeaking(false)
        setSpeaking(true)
        await a.play()
        return
      }
      const v = pickVoice(lang)
      if (!window.speechSynthesis || !v) return
      const u = new SpeechSynthesisUtterance(text)
      u.voice = v
      u.lang = v.lang
      u.onend = () => setSpeaking(false)
      setSpeaking(true)
      window.speechSynthesis.speak(u)
    } catch (e) {
      setSpeaking(false)
      setError(e)
    }
  }

  const askNow = async (text) => {
    const q = (text ?? transcript).trim()
    if (q.length < 5) return setError({ en: 'Please say or type a little more (5+ characters).', hi: 'कृपया थोड़ा और बोलें या लिखें (5+ अक्षर)।' })
    if (ai?.available && ai.needsConsent && !consentAI) return setError({ en: 'Tick the box to agree before using the online AI service.', hi: 'ऑनलाइन AI सेवा से पहले सहमति बॉक्स पर टिक करें।' })
    setBusy(true)
    setError(null)
    try {
      const a = await ask(q, consentAI)
      setAnswer(a)
      if (autoSpeak) speak(a.text)
    } catch (e) {
      setError(e)
    } finally {
      setBusy(false)
    }
  }

  const start = async () => {
    setError(null)
    if (sttNeedsConsent && !consentSTT) return setError({ en: 'Tick the box to agree first.', hi: 'पहले सहमति बॉक्स पर टिक करें।' })
    stopSpeaking()
    if (mode === 'browser') {
      const r = new BrowserSR()
      r.lang = LOCALE[lang]
      r.interimResults = true
      r.onresult = (e) => setTranscript([...e.results].map((x) => x[0].transcript).join(' '))
      r.onerror = (e) => setError({ en: `Voice input failed: ${e.error}. You can type instead.`, hi: `आवाज़ इनपुट विफल: ${e.error}। आप लिखकर भी पूछ सकते हैं।` })
      r.onend = () => setRecording(false)
      recRef.current = r
      setTranscript('')
      r.start()
      setRecording(true)
      return
    }
    try {
      const stream = await navigator.mediaDevices.getUserMedia({ audio: true })
      const rec = new MediaRecorder(stream)
      const chunks = []
      rec.ondataavailable = (e) => chunks.push(e.data)
      rec.onstop = async () => {
        stream.getTracks().forEach((t) => t.stop())
        setRecording(false)
        const blob = new Blob(chunks, { type: rec.mimeType || 'audio/webm' })
        setBusy(true)
        try {
          const file = new File([blob], 'speech.webm', { type: blob.type })
          const r = await api.upload('/voice/transcribe', file, { lang, consentExternal: consentSTT })
          setTranscript(r.data.text)
        } catch (e) {
          setError(e)
        } finally {
          setBusy(false)
        }
      }
      recRef.current = rec
      rec.start()
      setRecording(true)
    } catch {
      setError({ en: 'Microphone permission was denied or no microphone was found.', hi: 'माइक्रोफ़ोन की अनुमति नहीं मिली या माइक्रोफ़ोन नहीं मिला।' })
    }
  }
  const stop = () => recRef.current?.stop()

  const ttsLabel = tts?.available ? 'ok' : browserVoice ? 'ok' : 'unavailable'
  void voicesReady
  return (
    <div>
      <PageHeader icon={Mic} title={L('Voice assistant', 'आवाज़ सहायक')}
        subtitle={L('Press the microphone, speak your question in Hindi or English, and hear the answer.', 'माइक्रोफ़ोन दबाएं, हिंदी या अंग्रेज़ी में सवाल बोलें और जवाब सुनें।')} />
      <div className="mb-4"><AIStatusNote /></div>

      <div className="grid gap-5 lg:grid-cols-3">
        <Card className="space-y-4 lg:col-span-2">
          <div className="flex flex-wrap items-end gap-3">
            <div className="w-48">
              <label className="text-sm font-medium" htmlFor="vlang">{L('Speaking language', 'बोलने की भाषा')}</label>
              <Select id="vlang" value={lang} onChange={(e) => setLang(e.target.value)} options={[{ value: 'hi', label: 'हिन्दी' }, { value: 'en', label: 'English' }]} />
            </div>
            <label className="flex min-h-11 items-center gap-2 text-sm">
              <input type="checkbox" className="size-5" checked={autoSpeak} onChange={(e) => setAutoSpeak(e.target.checked)} /> {L('Read answers aloud', 'जवाब बोलकर सुनाएं')}
            </label>
          </div>

          {mode === 'none' ? (
            <Alert tone="unavailable" title={L('Voice input is not available here', 'यहाँ आवाज़ इनपुट उपलब्ध नहीं है')}>
              {L('This browser has no speech recognition and no speech server is set up. Type your question below instead.', 'इस ब्राउज़र में आवाज़ पहचान नहीं है और कोई स्पीच सर्वर चालू नहीं है। नीचे लिखकर पूछें।')}
            </Alert>
          ) : (
            <>
              {sttNeedsConsent && (
                <ConsentBox provider={mode === 'browser' ? L('browser speech service', 'ब्राउज़र स्पीच सेवा') : stt.provider} checked={consentSTT} onChange={setConsentSTT}
                  what={mode === 'browser'
                    ? L('Your browser (e.g. Chrome or Edge) sends your voice to its company\'s servers to turn it into text. Tick to agree, or type instead.', 'आपका ब्राउज़र (जैसे Chrome या Edge) आवाज़ को टेक्स्ट बनाने के लिए अपनी कंपनी के सर्वर पर भेजता है। सहमति के लिए टिक करें, या लिखकर पूछें।')
                    : undefined} />
              )}
              <div className="flex flex-col items-center gap-3 py-4">
                <button onClick={recording ? stop : start} disabled={busy}
                  className={cx('flex size-24 items-center justify-center rounded-full text-white shadow-lg transition focus-visible:ring-4',
                    recording ? 'animate-pulse bg-red-600' : 'bg-brand-600 hover:bg-brand-700', busy && 'opacity-50')}
                  aria-label={recording ? L('Stop recording', 'रिकॉर्डिंग रोकें') : L('Start speaking', 'बोलना शुरू करें')}>
                  {recording ? <Square className="size-10" /> : <Mic className="size-10" />}
                </button>
                <p className="text-sm font-medium text-slate-700" aria-live="polite">
                  {recording ? L('Listening… press again to stop', 'सुन रहा है… रोकने के लिए फिर दबाएं') : busy ? L('Working…', 'काम हो रहा है…') : L('Press to speak', 'बोलने के लिए दबाएं')}
                </p>
              </div>
            </>
          )}

          <div>
            <label htmlFor="transcript" className="flex items-center gap-2 text-sm font-medium"><Keyboard className="size-4" /> {L('What you said (you can edit it)', 'आपने क्या कहा (बदल सकते हैं)')}</label>
            <Textarea id="transcript" rows={3} maxLength={2000} value={transcript} onChange={(e) => setTranscript(e.target.value)} placeholder={L('Your words appear here. You can also type.', 'आपके शब्द यहाँ दिखेंगे। आप लिख भी सकते हैं।')} className="mt-1 text-lg" />
          </div>
          {ai?.available && ai.needsConsent && <ConsentBox provider={ai.provider} checked={consentAI} onChange={setConsentAI} />}
          <ErrorBox error={error} />
          <Button onClick={() => askNow()} loading={busy && !recording} disabled={!transcript.trim()} className="w-full">{L('Ask', 'पूछें')}</Button>

          {answer && (
            <div className="rounded-xl bg-slate-100 p-4" aria-live="polite">
              <div className="mb-2 flex items-center justify-between">
                <h2 className="font-bold">{L('Answer', 'जवाब')}</h2>
                {speaking ? (
                  <Button variant="secondary" icon={VolumeX} onClick={stopSpeaking}>{L('Stop', 'रोकें')}</Button>
                ) : (
                  <Button variant="secondary" icon={Volume2} onClick={() => speak(answer.text)} disabled={ttsLabel !== 'ok'}>{L('Listen', 'सुनें')}</Button>
                )}
              </div>
              <Answer m={answer} />
            </div>
          )}
        </Card>

        <Card>
          <h2 className="font-bold">{L('Voice services', 'आवाज़ सेवाएं')}</h2>
          <ul className="mt-3 space-y-3 text-sm">
            <li>
              <p className="font-medium">{L('Speech to text', 'आवाज़ से टेक्स्ट')}</p>
              <StatusBadge status={mode === 'none' ? 'unavailable' : mode === 'server' && !stt.needsConsent ? 'ok' : 'needs_consent'}
                label={mode === 'server' ? `${stt.provider}${stt.local ? L(' (this computer)', ' (यह कंप्यूटर)') : ''}` : mode === 'browser' ? L('Browser (online)', 'ब्राउज़र (ऑनलाइन)') : undefined} />
            </li>
            <li>
              <p className="font-medium">{L('Text to speech', 'टेक्स्ट से आवाज़')}</p>
              <StatusBadge status={ttsLabel}
                label={tts?.available ? tts.provider : browserVoice ? `${browserVoice.name}${browserVoice.localService ? '' : L(' (online voice)', ' (ऑनलाइन आवाज़)')}` : L(`No ${lang === 'hi' ? 'Hindi' : 'English'} voice installed`, `कोई ${lang === 'hi' ? 'हिंदी' : 'अंग्रेज़ी'} आवाज़ इंस्टॉल नहीं`)} />
              {!tts?.available && !browserVoice && (
                <p className="mt-1 text-xs text-slate-500">{L('Answers are shown as text. On Windows, add a Hindi voice in Settings → Time & language → Speech.', 'जवाब टेक्स्ट में दिखेंगे। Windows में Settings → Time & language → Speech में हिंदी आवाज़ जोड़ें।')}</p>
              )}
            </li>
            <li>
              <p className="font-medium">{L('Answers', 'जवाब')}</p>
              <StatusBadge status={ai?.available ? 'ok' : 'not_configured'} label={ai?.available ? ai.provider : L('Quick help (no AI)', 'त्वरित मदद (बिना AI)')} />
            </li>
          </ul>
          <p className="mt-4 text-xs text-slate-500">{L('Recordings are not stored.', 'रिकॉर्डिंग सेव नहीं की जाती।')}</p>
        </Card>
      </div>
    </div>
  )
}
