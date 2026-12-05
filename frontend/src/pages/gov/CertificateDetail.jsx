import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { ArrowLeft, ClipboardList, FileText, Landmark } from 'lucide-react'
import { useLang } from '../../context/LangContext.jsx'
import { api } from '../../lib/api.js'
import { fmtDate } from '../../lib/format.js'
import { Alert, Card, Disclaimer, ErrorBox, ExternalLink, PageHeader, Spinner } from '../../components/ui.jsx'
import { StatusBadge } from '../../components/StatusBadge.jsx'

export default function CertificateDetail() {
  const { id } = useParams()
  const { L, pick, lang } = useLang()
  const [res, setRes] = useState(null)
  const [error, setError] = useState(null)

  useEffect(() => {
    api.get(`/certificates/${id}`).then(setRes).catch(setError)
  }, [id])

  if (error) return <ErrorBox error={error} />
  if (!res) return <Spinner />
  const c = res.data
  return (
    <div>
      <Link to="/certificates" className="mb-3 inline-flex items-center gap-1 text-sm font-medium text-brand-700"><ArrowLeft className="size-4" /> {L('All certificates', 'सभी प्रमाण पत्र')}</Link>
      <PageHeader icon={Landmark} title={pick(c, 'name')} subtitle={pick(c, 'description')}>
        <StatusBadge status={c.verificationStatus} size="lg" />
      </PageHeader>
      {c.verificationStatus !== 'verified' && (
        <Alert tone="warning" className="mb-4" title={L('This information has not been verified yet', 'यह जानकारी अभी सत्यापित नहीं है')}>
          {L('Confirm fees and documents on the official portal before you apply.', 'आवेदन से पहले शुल्क और दस्तावेज़ आधिकारिक पोर्टल पर जांचें।')}
        </Alert>
      )}
      <div className="grid gap-4 lg:grid-cols-3">
        <Card className="lg:col-span-2">
          <h2 className="font-bold">{L('Steps', 'चरण')}</h2>
          <ol className="mt-2 space-y-3">
            {c.steps?.map((s) => (
              <li key={s.id} className="flex gap-3">
                <span className="flex size-7 shrink-0 items-center justify-center rounded-full bg-brand-600 text-sm font-bold text-white">{s.stepNo}</span>
                <span className="pt-0.5">{pick(s, 'text')}</span>
              </li>
            ))}
          </ol>
          <h2 className="mt-6 flex items-center gap-2 font-bold"><FileText className="size-5" /> {L('Documents needed', 'ज़रूरी दस्तावेज़')}</h2>
          <ul className="mt-2 space-y-1.5">
            {c.documents?.map((d) => (
              <li key={d.id} className="flex items-center gap-2 text-sm">
                <span className={`rounded px-1.5 py-0.5 text-xs font-semibold ${d.mandatory ? 'bg-red-100 text-red-800' : 'bg-slate-100 text-slate-700'}`}>
                  {d.mandatory ? L('Required', 'ज़रूरी') : L('If available', 'यदि हो')}
                </span>
                {pick(d, 'name')}
              </li>
            ))}
          </ul>
        </Card>
        <Card>
          <dl className="space-y-3 text-sm">
            <div><dt className="text-slate-500">{L('Issued by', 'जारीकर्ता')}</dt><dd className="font-medium">{pick(c, 'issuingAuthority')}</dd></div>
            <div><dt className="text-slate-500">{L('Fee', 'शुल्क')}</dt><dd className="font-medium">{pick(c, 'fee')}</dd></div>
            <div><dt className="text-slate-500">{L('Time taken', 'लगने वाला समय')}</dt><dd className="font-medium">{pick(c, 'processingTime')}</dd></div>
            <div><dt className="text-slate-500">{L('Official website', 'आधिकारिक वेबसाइट')}</dt><dd><ExternalLink href={c.officialUrl} /></dd></div>
            <div><dt className="text-slate-500">{L('Last verified', 'अंतिम सत्यापन')}</dt><dd className="font-medium">{c.lastVerifiedOn ? fmtDate(c.lastVerifiedOn, lang) : L('Never', 'कभी नहीं')}</dd></div>
          </dl>
          <Link to={`/applications?new=${encodeURIComponent(pick(c, 'name'))}&portal=${encodeURIComponent(c.officialUrl || '')}`}
            className="mt-4 flex items-center justify-center gap-2 rounded-lg bg-brand-600 px-4 py-2.5 text-sm font-semibold text-white hover:bg-brand-700">
            <ClipboardList className="size-4" /> {L('I applied – track it', 'मैंने आवेदन किया – ट्रैक करें')}
          </Link>
        </Card>
      </div>
      <Disclaimer meta={res.meta} />
    </div>
  )
}
