import { useState } from 'react'
import { FileSearch } from 'lucide-react'
import { useLang } from '../../context/LangContext.jsx'
import { useCapabilities } from '../../context/CapabilitiesContext.jsx'
import { api } from '../../lib/api.js'
import { Alert, Button, Card, ErrorBox, FileInput, PageHeader } from '../../components/ui.jsx'
import { DocAnalysis } from '../../components/DocAnalysis.jsx'

export default function DocumentCheck() {
  const { L } = useLang()
  const { caps } = useCapabilities()
  const [file, setFile] = useState(null)
  const [res, setRes] = useState(null)
  const [error, setError] = useState(null)
  const [busy, setBusy] = useState(false)
  const max = caps?.maxUploadMB || 10

  const run = async () => {
    if (!file) return setError({ en: 'Choose a file first.', hi: 'पहले फ़ाइल चुनें।' })
    if (file.size > max * 1024 * 1024) return setError({ en: `The file is larger than ${max} MB.`, hi: `फ़ाइल ${max} MB से बड़ी है।` })
    setBusy(true)
    setError(null)
    setRes(null)
    try {
      setRes(await api.upload('/cyber/document', file))
    } catch (err) {
      setError(err)
    } finally {
      setBusy(false)
    }
  }
  return (
    <div>
      <PageHeader icon={FileSearch} title={L('Fake document & image analysis', 'नकली दस्तावेज़ व छवि जांच')}
        subtitle={L('Looks for signs of editing in photos and hidden active content in PDFs. The file is checked and then discarded – it is not stored.', 'फ़ोटो में बदलाव के संकेत और PDF में छिपी सक्रिय सामग्री खोजता है। फ़ाइल जांच के बाद हटा दी जाती है – सेव नहीं होती।')} />
      <Alert tone="warning" className="mb-4" title={L('This cannot prove a document is genuine', 'यह किसी दस्तावेज़ को असली साबित नहीं कर सकता')}>
        {L('Only the issuing office can confirm a certificate. Our checks only find warning signs.', 'केवल जारी करने वाला कार्यालय प्रमाण पत्र की पुष्टि कर सकता है। हमारी जांच केवल चेतावनी संकेत खोजती है।')}
      </Alert>
      <div className="grid gap-5 lg:grid-cols-2">
        <Card className="space-y-3">
          <FileInput accept="image/jpeg,image/png,image/webp,application/pdf" file={file} onFile={(f) => { setFile(f); setRes(null) }} hint={L(`PDF, JPEG, PNG or WebP, up to ${max} MB`, `PDF, JPEG, PNG या WebP, ${max} MB तक`)} />
          <ErrorBox error={error} />
          <Button onClick={run} loading={busy} icon={FileSearch} className="w-full">{L('Analyse file', 'फ़ाइल जांचें')}</Button>
        </Card>
        <div>{res && <DocAnalysis data={res.data} meta={res.meta} />}</div>
      </div>
    </div>
  )
}
