// Shared dashboard for notaries and stamp vendors. They manage their own directory listing;
// an admin must verify it before citizens can see it. Any edit sends it back for review.
import { useEffect, useState } from 'react'
import { BadgeCheck, Building2, Landmark, Phone, Save } from 'lucide-react'
import { useAuth } from '../../context/AuthContext.jsx'
import { useLang } from '../../context/LangContext.jsx'
import { api } from '../../lib/api.js'
import { fmtDate } from '../../lib/format.js'
import { rules, validate } from '../../lib/validate.js'
import { Alert, Button, Card, ErrorBox, Field, Input, PageHeader, Select, Spinner } from '../../components/ui.jsx'
import { StatusBadge } from '../../components/StatusBadge.jsx'

const empty = { name: '', stateCode: 'RJ', districtId: '', address: '', phone: '', email: '', languages: 'hi,en', licenceNo: '', licenceAuthority: '' }
const FIELDS = Object.keys(empty)

export default function PartnerDashboard({ kind }) {
  const { L, pick, lang } = useLang()
  const { user } = useAuth()
  const isNotary = kind === 'notary'
  const [listing, setListing] = useState(undefined) // undefined = loading, null = none yet
  const [form, setForm] = useState(empty)
  const [districts, setDistricts] = useState([])
  const [errors, setErrors] = useState({})
  const [error, setError] = useState(null)
  const [busy, setBusy] = useState(false)
  const [saved, setSaved] = useState(false)

  useEffect(() => {
    api.get('/directory/me')
      .then((r) => {
        setListing(r.data)
        setForm(Object.fromEntries(FIELDS.map((k) => [k, r.data[k] ?? ''])))
      })
      .catch((e) => {
        if (e.status === 404) {
          setListing(null)
          setForm({ ...empty, name: user?.fullName || '', email: user?.email || '', stateCode: user?.stateCode || 'RJ' })
        } else setError(e)
      })
  }, [user])
  useEffect(() => {
    api.get(`/states/${form.stateCode || 'RJ'}/districts`).then((r) => setDistricts(r.data)).catch(() => setDistricts([]))
  }, [form.stateCode])

  const set = (k) => (e) => { setSaved(false); setForm({ ...form, [k]: e.target.value }) }
  const submit = async (e) => {
    e.preventDefault()
    const errs = validate({
      name: [rules.required, rules.min(2), rules.max(120)],
      address: [rules.required, rules.max(300)],
      phone: [rules.phone],
      email: [(v) => (v ? rules.email(v) : null)],
      languages: [rules.max(60)],
      licenceNo: [rules.required, rules.max(60)],
      licenceAuthority: [rules.required, rules.max(200)],
    }, form)
    setErrors(errs)
    if (Object.keys(errs).length) return
    if (listing?.verificationStatus === 'verified' && !confirm(L('Saving changes hides your listing until an admin checks it again. Continue?', 'बदलाव सेव करने पर एडमिन की दोबारा जांच तक आपकी लिस्टिंग छिप जाएगी। जारी रखें?'))) return
    const body = { ...form, districtId: form.districtId || undefined, phone: form.phone || undefined, email: form.email || undefined }
    setBusy(true)
    setError(null)
    try {
      const r = await api.put('/directory/me', body)
      setListing(r.data)
      setSaved(true)
    } catch (err) {
      setError(err)
    } finally {
      setBusy(false)
    }
  }
  const msg = (k) => errors[k] && L(...errors[k])

  const status = listing?.verificationStatus
  const explain = {
    verified: L('Citizens can find you in the directory. "Verified" means an admin checked your licence details – it does not verify documents or stamp papers.', 'नागरिक आपको निर्देशिका में देख सकते हैं। "सत्यापित" का अर्थ है एडमिन ने लाइसेंस विवरण जांचे – यह दस्तावेज़ या स्टाम्प पेपर सत्यापित नहीं करता।'),
    pending: L('Waiting for an admin to check your licence details. Citizens cannot see your listing yet.', 'एडमिन द्वारा लाइसेंस विवरण की जांच बाकी है। नागरिक अभी आपकी लिस्टिंग नहीं देख सकते।'),
    rejected: L('An admin could not confirm these details. Correct them and save to ask for a new check.', 'एडमिन इन विवरणों की पुष्टि नहीं कर सके। सुधारकर सेव करें ताकि दोबारा जांच हो।'),
  }
  const title = isNotary ? L('Notary dashboard', 'नोटरी डैशबोर्ड') : L('Stamp vendor dashboard', 'स्टाम्प विक्रेता डैशबोर्ड')
  if (listing === undefined && !error) return <Spinner />

  return (
    <div>
      <PageHeader icon={isNotary ? Landmark : Building2} title={title}
        subtitle={L('Keep your public directory listing correct. Only admin-verified listings are shown to citizens.', 'अपनी सार्वजनिक लिस्टिंग सही रखें। नागरिकों को केवल एडमिन द्वारा सत्यापित लिस्टिंग दिखती है।')} />
      <div className="grid gap-5 lg:grid-cols-3">
        <Card className="lg:col-span-2">
          <h2 className="font-bold">{listing ? L('Your listing', 'आपकी लिस्टिंग') : L('Create your listing', 'अपनी लिस्टिंग बनाएं')}</h2>
          <form onSubmit={submit} noValidate className="mt-3 grid gap-3 sm:grid-cols-2">
            <Field label={isNotary ? L('Name as on notary licence', 'नोटरी लाइसेंस पर नाम') : L('Name / shop name', 'नाम / दुकान का नाम')} required error={msg('name')}>
              {(id) => <Input id={id} value={form.name} onChange={set('name')} aria-invalid={!!errors.name} />}
            </Field>
            <Field label={L('District', 'ज़िला')}>
              {(id) => <Select id={id} value={form.districtId} onChange={set('districtId')} placeholder={L('Choose district', 'ज़िला चुनें')} options={districts.map((d) => ({ value: d.id, label: pick(d, 'name') }))} />}
            </Field>
            <div className="sm:col-span-2">
              <Field label={L('Office address', 'कार्यालय का पता')} required error={msg('address')}>
                {(id) => <Input id={id} value={form.address} onChange={set('address')} aria-invalid={!!errors.address} />}
              </Field>
            </div>
            <Field label={L('Phone (10 digits)', 'फ़ोन (10 अंक)')} error={msg('phone')}>
              {(id) => <Input id={id} inputMode="numeric" maxLength={10} value={form.phone} onChange={set('phone')} aria-invalid={!!errors.phone} />}
            </Field>
            <Field label={L('Email', 'ईमेल')} error={msg('email')}>
              {(id) => <Input id={id} type="email" value={form.email} onChange={set('email')} aria-invalid={!!errors.email} />}
            </Field>
            <Field label={isNotary ? L('Notary registration number', 'नोटरी पंजीकरण संख्या') : L('Stamp vendor licence number', 'स्टाम्प विक्रेता लाइसेंस संख्या')} required error={msg('licenceNo')}>
              {(id) => <Input id={id} value={form.licenceNo} onChange={set('licenceNo')} aria-invalid={!!errors.licenceNo} />}
            </Field>
            <Field label={L('Issued by', 'जारीकर्ता')} required error={msg('licenceAuthority')}
              hint={isNotary ? L('e.g. Government of Rajasthan, Law Department', 'जैसे राजस्थान सरकार, विधि विभाग') : L('e.g. District Treasury Office', 'जैसे ज़िला कोषागार कार्यालय')}>
              {(id) => <Input id={id} value={form.licenceAuthority} onChange={set('licenceAuthority')} aria-invalid={!!errors.licenceAuthority} />}
            </Field>
            <Field label={L('Languages', 'भाषाएं')} hint="hi,en" error={msg('languages')}>
              {(id) => <Input id={id} value={form.languages} onChange={set('languages')} />}
            </Field>
            <div className="space-y-2 sm:col-span-2">
              <ErrorBox error={error} />
              {saved && <Alert tone="success">{L('Saved. Your listing is now waiting for admin verification.', 'सेव हो गया। आपकी लिस्टिंग अब एडमिन सत्यापन की प्रतीक्षा में है।')}</Alert>}
              <Button type="submit" icon={Save} loading={busy}>{listing ? L('Save changes', 'बदलाव सेव करें') : L('Submit for verification', 'सत्यापन के लिए भेजें')}</Button>
            </div>
          </form>
        </Card>

        <div className="space-y-4">
          <Card>
            <h2 className="font-bold">{L('Verification status', 'सत्यापन स्थिति')}</h2>
            {listing ? (
              <div className="mt-2 space-y-2 text-sm">
                <StatusBadge status={status} size="lg" />
                <p>{explain[status]}</p>
                {listing.verifiedOn && <p className="text-xs text-slate-500">{L('Verified on', 'सत्यापन तिथि')}: {fmtDate(listing.verifiedOn, lang)}</p>}
              </div>
            ) : (
              <p className="mt-2 text-sm text-slate-600">{L('You have no listing yet. Fill the form to create one.', 'अभी आपकी कोई लिस्टिंग नहीं है। फ़ॉर्म भरकर बनाएं।')}</p>
            )}
          </Card>
          {listing && (
            <Card>
              <h2 className="text-sm font-semibold text-slate-600">{L('How citizens see it', 'नागरिकों को ऐसा दिखेगा')}</h2>
              <div className="mt-2 rounded-lg border border-slate-200 p-3 text-sm">
                <p className="flex items-center gap-1 font-semibold">{listing.name}{status === 'verified' && <BadgeCheck className="size-4 text-green-700" aria-label={L('Verified', 'सत्यापित')} />}</p>
                <p className="text-slate-600">{listing.address}</p>
                {listing.phone && <p className="mt-1 flex items-center gap-1"><Phone className="size-4" aria-hidden /> {listing.phone}</p>}
              </div>
              {status !== 'verified' && <p className="mt-2 text-xs text-amber-800">{L('Not visible to citizens until verified.', 'सत्यापन तक नागरिकों को नहीं दिखेगा।')}</p>}
            </Card>
          )}
          <Alert tone="info">
            {L('LegalEase cannot verify stamp papers or notarise documents. Direct citizens to the official e-stamping or treasury channel for stamp verification.', 'LegalEase स्टाम्प पेपर सत्यापित या दस्तावेज़ नोटराइज़ नहीं कर सकता। स्टाम्प सत्यापन के लिए नागरिकों को आधिकारिक ई-स्टाम्पिंग या कोषागार से संपर्क करने को कहें।')}
          </Alert>
        </div>
      </div>
    </div>
  )
}
