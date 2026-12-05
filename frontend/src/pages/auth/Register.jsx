import { useEffect, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { UserPlus } from 'lucide-react'
import { useAuth } from '../../context/AuthContext.jsx'
import { useLang } from '../../context/LangContext.jsx'
import { api } from '../../lib/api.js'
import { Button, Card, ErrorBox, Field, Input, Select } from '../../components/ui.jsx'
import { rules, validate } from '../../lib/validate.js'
import { homeFor } from './Login.jsx'

export default function Register() {
  const { L, lang, pick } = useLang()
  const { register, stateCode, setStateCode } = useAuth()
  const nav = useNavigate()
  const [states, setStates] = useState([])
  const [form, setForm] = useState({ fullName: '', email: '', phone: '', password: '', confirm: '', role: 'user', preferredLang: lang, stateCode: stateCode || 'RJ' })
  const [errors, setErrors] = useState({})
  const [error, setError] = useState(null)
  const [busy, setBusy] = useState(false)

  useEffect(() => {
    api.get('/states').then((r) => setStates(r.data)).catch(() => {})
  }, [])

  const set = (k) => (e) => setForm({ ...form, [k]: e.target.value })
  const submit = async (e) => {
    e.preventDefault()
    const errs = validate(
      {
        fullName: [rules.required, rules.min(2), rules.max(120)],
        email: [rules.required, rules.email],
        phone: [rules.phone],
        password: [rules.required, rules.password],
        confirm: [(v) => (v === form.password ? null : ['Passwords do not match.', 'पासवर्ड मेल नहीं खाते।'])],
      },
      form,
    )
    setErrors(errs)
    if (Object.keys(errs).length) return
    setBusy(true)
    setError(null)
    try {
      const { confirm: _c, phone, ...body } = form
      if (phone) body.phone = phone
      const u = await register(body)
      setStateCode(form.stateCode)
      nav(homeFor(u.role), { replace: true })
    } catch (err) {
      setError(err)
    } finally {
      setBusy(false)
    }
  }
  const msg = (k) => errors[k] && L(...errors[k])

  return (
    <div className="mx-auto max-w-xl">
      <Card>
        <h1 className="flex items-center gap-2 text-xl font-bold">
          <UserPlus className="size-6 text-brand-600" aria-hidden /> {L('Create your account', 'अपना खाता बनाएं')}
        </h1>
        <form className="mt-4 grid gap-4 sm:grid-cols-2" onSubmit={submit} noValidate>
          <div className="sm:col-span-2">
            <Field label={L('I am a', 'मैं हूँ')}>
              {(id) => (
                <Select id={id} value={form.role} onChange={set('role')} options={[
                  { value: 'user', label: L('Citizen', 'नागरिक') },
                  { value: 'notary', label: L('Notary (needs admin verification)', 'नोटरी (एडमिन सत्यापन ज़रूरी)') },
                  { value: 'vendor', label: L('Stamp vendor (needs admin verification)', 'स्टाम्प विक्रेता (एडमिन सत्यापन ज़रूरी)') },
                ]} />
              )}
            </Field>
          </div>
          <Field label={L('Full name', 'पूरा नाम')} error={msg('fullName')} required>
            {(id) => <Input id={id} autoComplete="name" value={form.fullName} onChange={set('fullName')} aria-invalid={!!errors.fullName} />}
          </Field>
          <Field label={L('Mobile (optional)', 'मोबाइल (वैकल्पिक)')} error={msg('phone')}>
            {(id) => <Input id={id} inputMode="numeric" maxLength={10} autoComplete="tel-national" value={form.phone} onChange={set('phone')} aria-invalid={!!errors.phone} />}
          </Field>
          <div className="sm:col-span-2">
            <Field label={L('Email', 'ईमेल')} error={msg('email')} required>
              {(id) => <Input id={id} type="email" autoComplete="email" value={form.email} onChange={set('email')} aria-invalid={!!errors.email} />}
            </Field>
          </div>
          <Field label={L('Password', 'पासवर्ड')} error={msg('password')} hint={L('10+ characters, a letter and a number', '10+ अक्षर, एक अक्षर और एक अंक')} required>
            {(id) => <Input id={id} type="password" autoComplete="new-password" value={form.password} onChange={set('password')} aria-invalid={!!errors.password} />}
          </Field>
          <Field label={L('Confirm password', 'पासवर्ड दोबारा')} error={msg('confirm')} required>
            {(id) => <Input id={id} type="password" autoComplete="new-password" value={form.confirm} onChange={set('confirm')} aria-invalid={!!errors.confirm} />}
          </Field>
          <Field label={L('Preferred language', 'पसंदीदा भाषा')}>
            {(id) => <Select id={id} value={form.preferredLang} onChange={set('preferredLang')} options={[{ value: 'hi', label: 'हिन्दी' }, { value: 'en', label: 'English' }]} />}
          </Field>
          <Field label={L('State', 'राज्य')}>
            {(id) => (
              <Select id={id} value={form.stateCode} onChange={set('stateCode')}
                options={(states.length ? states : [{ code: 'RJ', nameEn: 'Rajasthan', nameHi: 'राजस्थान' }]).map((s) => ({ value: s.code, label: pick(s, 'name') }))} />
            )}
          </Field>
          <div className="sm:col-span-2 space-y-3">
            <ErrorBox error={error} />
            <Button type="submit" loading={busy} className="w-full">
              {L('Create account', 'खाता बनाएं')}
            </Button>
            <p className="text-xs text-slate-500">
              {L('Your password is stored only as a secure hash (Argon2id). Nobody, including admins, can read it.', 'आपका पासवर्ड केवल सुरक्षित हैश (Argon2id) के रूप में रखा जाता है। एडमिन भी इसे नहीं पढ़ सकते।')}
            </p>
          </div>
        </form>
        <p className="mt-4 text-sm text-slate-600">
          {L('Already have an account?', 'पहले से खाता है?')}{' '}
          <Link to="/login" className="font-semibold text-brand-700 underline">{L('Sign in', 'लॉग इन')}</Link>
        </p>
      </Card>
    </div>
  )
}
