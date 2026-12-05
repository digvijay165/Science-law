import { useState } from 'react'
import { Link, useNavigate, useSearchParams } from 'react-router-dom'
import { LogIn } from 'lucide-react'
import { useAuth } from '../../context/AuthContext.jsx'
import { useLang } from '../../context/LangContext.jsx'
import { Button, Card, ErrorBox, Field, Input } from '../../components/ui.jsx'
import { rules, validate } from '../../lib/validate.js'

export const homeFor = (role) => ({ admin: '/admin', notary: '/notary', vendor: '/vendor' })[role] || '/dashboard'

export default function Login() {
  const { L } = useLang()
  const { login } = useAuth()
  const nav = useNavigate()
  const [params] = useSearchParams()
  const [form, setForm] = useState({ email: '', password: '' })
  const [errors, setErrors] = useState({})
  const [error, setError] = useState(null)
  const [busy, setBusy] = useState(false)

  const submit = async (e) => {
    e.preventDefault()
    const errs = validate({ email: [rules.required, rules.email], password: [rules.required] }, form)
    setErrors(errs)
    if (Object.keys(errs).length) return
    setBusy(true)
    setError(null)
    try {
      const u = await login(form.email.trim(), form.password)
      nav(params.get('next') || homeFor(u.role), { replace: true })
    } catch (err) {
      setError(err)
    } finally {
      setBusy(false)
    }
  }
  const msg = (k) => errors[k] && L(...errors[k])

  return (
    <div className="mx-auto max-w-md">
      <Card>
        <h1 className="flex items-center gap-2 text-xl font-bold">
          <LogIn className="size-6 text-brand-600" aria-hidden /> {L('Sign in', 'लॉग इन करें')}
        </h1>
        <form className="mt-4 space-y-4" onSubmit={submit} noValidate>
          <Field label={L('Email', 'ईमेल')} error={msg('email')} required>
            {(id) => (
              <Input id={id} type="email" autoComplete="email" value={form.email} aria-invalid={!!errors.email}
                onChange={(e) => setForm({ ...form, email: e.target.value })} />
            )}
          </Field>
          <Field label={L('Password', 'पासवर्ड')} error={msg('password')} required>
            {(id) => (
              <Input id={id} type="password" autoComplete="current-password" value={form.password} aria-invalid={!!errors.password}
                onChange={(e) => setForm({ ...form, password: e.target.value })} />
            )}
          </Field>
          <ErrorBox error={error} />
          <Button type="submit" loading={busy} className="w-full">
            {L('Sign in', 'लॉग इन करें')}
          </Button>
        </form>
        <p className="mt-4 text-sm text-slate-600">
          {L('New here?', 'नए हैं?')}{' '}
          <Link to="/register" className="font-semibold text-brand-700 underline">
            {L('Create an account', 'खाता बनाएं')}
          </Link>
        </p>
        <p className="mt-2 text-xs text-slate-500">
          {L('After 5 wrong passwords the account is locked for 15 minutes.', '5 बार गलत पासवर्ड पर खाता 15 मिनट के लिए बंद हो जाता है।')}
        </p>
      </Card>
    </div>
  )
}
