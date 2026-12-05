import { useEffect, useState } from 'react'
import { Archive, Eraser, RefreshCw } from 'lucide-react'
import { useLang } from '../../context/LangContext.jsx'
import { api } from '../../lib/api.js'
import { Alert, Button, Card, ErrorBox, Spinner } from '../../components/ui.jsx'
import { StatusBadge } from '../../components/StatusBadge.jsx'

export const aiState = (p) => (p.available ? 'ok' : p.blocked ? 'blocked' : 'not_configured')

export default function Overview() {
  const { L } = useLang()
  const [d, setD] = useState(null)
  const [error, setError] = useState(null)
  const [busy, setBusy] = useState('')
  const [msg, setMsg] = useState(null)

  const load = () => {
    setError(null)
    setD(null)
    api.get('/admin/integrations').then((r) => setD(r.data)).catch(setError)
  }
  useEffect(load, [])

  const act = async (key, question, fn) => {
    if (!confirm(question)) return
    setBusy(key)
    setMsg(null)
    try {
      setMsg({ tone: 'success', text: await fn() })
    } catch (e) {
      setMsg({ tone: 'danger', text: L(e.en, e.hi) })
    } finally {
      setBusy('')
    }
  }

  const rows = d && [
    [L('Malware scanner (ClamAV)', 'मैलवेयर स्कैनर (ClamAV)'), d.clamav, L('Optional. Without it, uploads are marked "not scanned" – never "clean".', 'वैकल्पिक। इसके बिना अपलोड "स्कैन नहीं" दिखते हैं – कभी "सुरक्षित" नहीं।')],
    [L('OCR (Tesseract)', 'OCR (Tesseract)'), d.tesseract, L('Reads text from images for masking and DocTrace.', 'छवियों से टेक्स्ट पढ़ता है।')],
    [L('AI text assistant', 'AI टेक्स्ट सहायक'), aiState(d.ai.text), d.ai.text.provider],
    [L('Speech-to-text', 'आवाज़ से टेक्स्ट'), aiState(d.ai.speechToText), d.ai.speechToText.provider],
    [L('Text-to-speech', 'टेक्स्ट से आवाज़'), aiState(d.ai.textToSpeech), d.ai.textToSpeech.available ? d.ai.textToSpeech.provider : L('browser voice is used instead', 'ब्राउज़र की आवाज़ इस्तेमाल होगी')],
    [L('Google Safe Browsing', 'Google Safe Browsing'), d.safeBrowsing ? 'ok' : 'not_configured', L('Needs a free API key in backend .env', 'backend .env में मुफ़्त API key चाहिए')],
    [L('Domain age (RDAP)', 'डोमेन आयु (RDAP)'), d.domainAge ? 'ok' : 'not_configured', 'RDAP_ENABLED'],
  ]
  return (
    <div className="grid gap-5 lg:grid-cols-3">
      <Card className="lg:col-span-2">
        <div className="flex items-center justify-between gap-2">
          <h2 className="font-bold">{L('Services on this computer', 'इस कंप्यूटर की सेवाएं')}</h2>
          <Button variant="secondary" icon={RefreshCw} onClick={load}>{L('Re-check', 'फिर जांचें')}</Button>
        </div>
        <ErrorBox error={error} onRetry={load} />
        {!d && !error && <Spinner />}
        {d && (
          <table className="mt-3 w-full text-sm">
            <tbody className="divide-y divide-slate-100">
              {rows.map(([name, st, note]) => (
                <tr key={name}>
                  <td className="py-2 pr-2 font-medium">{name}<p className="text-xs font-normal text-slate-500">{note}</p></td>
                  <td className="py-2 text-right"><StatusBadge status={st} /></td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
        <p className="mt-3 text-xs text-slate-500">
          {L('Official verification of stamp papers, DigiLocker and application status is not connected – it needs government API access.', 'स्टाम्प पेपर, DigiLocker और आवेदन स्थिति का आधिकारिक सत्यापन जुड़ा नहीं है – इसके लिए सरकारी API पहुंच चाहिए।')}
        </p>
      </Card>
      <Card className="space-y-3">
        <h2 className="font-bold">{L('Maintenance', 'रखरखाव')}</h2>
        <Button icon={Archive} loading={busy === 'backup'} className="w-full"
          onClick={() => act('backup', L('Create a backup now?', 'अभी बैकअप बनाएं?'), async () => {
            const r = await api.post('/admin/backup')
            return `${r.data.backupDir} — ${r.data.note}`
          })}>
          {L('Back up now', 'अभी बैकअप लें')}
        </Button>
        <Button variant="secondary" icon={Eraser} loading={busy === 'ret'} className="w-full"
          onClick={() => act('ret', L('Delete old audit logs and old link/message checks now?', 'पुराने ऑडिट लॉग और पुरानी जांचें अभी हटाएं?'), async () => {
            const r = await api.post('/admin/retention/run')
            return L(`Deleted ${r.data.auditLogsDeleted} audit entries and ${r.data.cyberChecksDeleted} old checks.`, `${r.data.auditLogsDeleted} ऑडिट प्रविष्टियां और ${r.data.cyberChecksDeleted} पुरानी जांचें हटाई गईं।`)
          })}>
          {L('Apply data retention', 'डेटा प्रतिधारण लागू करें')}
        </Button>
        {msg && <Alert tone={msg.tone}><span className="break-all">{msg.text}</span></Alert>}
        <p className="text-xs text-slate-500">{L('Keep MASTER_KEY backed up separately. Without it, backed-up files cannot be decrypted.', 'MASTER_KEY का अलग से बैकअप रखें। इसके बिना फ़ाइलें नहीं खुलेंगी।')}</p>
      </Card>
    </div>
  )
}
