import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { ArrowLeft, FileText, Gauge } from 'lucide-react'
import { useLang } from '../../context/LangContext.jsx'
import { api } from '../../lib/api.js'
import { fmtDate } from '../../lib/format.js'
import { Alert, Card, Disclaimer, ErrorBox, ExternalLink, PageHeader, Spinner } from '../../components/ui.jsx'
import { StatusBadge } from '../../components/StatusBadge.jsx'

export default function SchemeDetail() {
  const { id } = useParams()
  const { L, pick, lang } = useLang()
  const [res, setRes] = useState(null)
  const [error, setError] = useState(null)
  useEffect(() => {
    api.get(`/schemes/${id}`).then(setRes).catch(setError)
  }, [id])
  if (error) return <ErrorBox error={error} />
  if (!res) return <Spinner />
  const { scheme: s, eligibilityRules: r } = res.data
  const ruleLines = []
  if (r?.minAge != null) ruleLines.push(L(`Minimum age ${r.minAge}`, `न्यूनतम आयु ${r.minAge}`))
  if (r?.maxAge != null) ruleLines.push(L(`Maximum age ${r.maxAge}`, `अधिकतम आयु ${r.maxAge}`))
  if (r?.maxAnnualIncome != null) ruleLines.push(L(`Family income up to ₹${r.maxAnnualIncome.toLocaleString('en-IN')} a year`, `पारिवारिक आय ₹${r.maxAnnualIncome.toLocaleString('en-IN')} प्रति वर्ष तक`))
  if (r?.categories?.length) ruleLines.push(L('Category: ', 'वर्ग: ') + r.categories.join(', ').toUpperCase())
  if (r?.occupations?.length) ruleLines.push(L('Occupation: ', 'व्यवसाय: ') + r.occupations.join(', '))
  if (r?.educationLevels?.length) ruleLines.push(L('Education: ', 'शिक्षा: ') + r.educationLevels.join(', '))
  if (r?.notes) ruleLines.push(L('Also: ', 'साथ ही: ') + r.notes)

  return (
    <div>
      <Link to="/schemes" className="mb-3 inline-flex items-center gap-1 text-sm font-medium text-brand-700"><ArrowLeft className="size-4" /> {L('All schemes', 'सभी योजनाएं')}</Link>
      <PageHeader icon={Gauge} title={pick(s, 'name')} subtitle={pick(s, 'department')}>
        <StatusBadge status={s.freshness} size="lg" />
      </PageHeader>
      {s.verificationStatus !== 'verified' && (
        <Alert tone="warning" className="mb-4" title={L('Not yet verified against the official source', 'अभी आधिकारिक स्रोत से सत्यापित नहीं')}>
          {L('Check the official website before applying.', 'आवेदन से पहले आधिकारिक वेबसाइट देखें।')}
        </Alert>
      )}
      <div className="grid gap-4 lg:grid-cols-3">
        <Card className="space-y-4 lg:col-span-2">
          <div><h2 className="font-bold">{L('Benefit', 'लाभ')}</h2><p>{pick(s, 'benefit')}</p></div>
          <div><h2 className="font-bold">{L('About', 'जानकारी')}</h2><p>{pick(s, 'description')}</p></div>
          <div><h2 className="font-bold">{L('How to apply', 'आवेदन कैसे करें')}</h2><p>{pick(s, 'procedure')}</p></div>
          <div>
            <h2 className="font-bold">{L('Recorded eligibility rules', 'दर्ज पात्रता नियम')}</h2>
            <ul className="mt-1 list-disc pl-5 text-sm">{ruleLines.length ? ruleLines.map((l) => <li key={l}>{l}</li>) : <li>{L('No rules recorded', 'कोई नियम दर्ज नहीं')}</li>}</ul>
          </div>
          <div>
            <h2 className="flex items-center gap-2 font-bold"><FileText className="size-5" /> {L('Documents needed', 'ज़रूरी दस्तावेज़')}</h2>
            <ul className="mt-1 list-disc pl-5 text-sm">{s.documents?.map((d) => <li key={d.id}>{pick(d, 'name')}{!d.mandatory && L(' (if available)', ' (यदि हो)')}</li>)}</ul>
          </div>
        </Card>
        <Card>
          <dl className="space-y-3 text-sm">
            <div><dt className="text-slate-500">{L('Official website', 'आधिकारिक वेबसाइट')}</dt><dd><ExternalLink href={s.officialUrl} /></dd></div>
            <div><dt className="text-slate-500">{L('Apply at', 'यहाँ आवेदन करें')}</dt><dd><ExternalLink href={s.applyUrl} /></dd></div>
            <div><dt className="text-slate-500">{L('Information source', 'जानकारी का स्रोत')}</dt><dd><ExternalLink href={s.sourceUrl} /></dd></div>
            <div><dt className="text-slate-500">{L('Last verified', 'अंतिम सत्यापन')}</dt><dd>{s.lastVerifiedOn ? fmtDate(s.lastVerifiedOn, lang) : L('Never', 'कभी नहीं')}</dd></div>
          </dl>
        </Card>
      </div>
      <Disclaimer meta={res.meta} />
    </div>
  )
}
