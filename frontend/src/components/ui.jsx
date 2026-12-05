// Small building blocks used by every page. Keep pages simple by reusing these.
import { useId, useRef, useState } from 'react'
import { AlertTriangle, CheckCircle2, ExternalLink as ExtIcon, Info, Loader2, UploadCloud, XCircle } from 'lucide-react'
import { useLang } from '../context/LangContext.jsx'

export function cx(...c) {
  return c.filter(Boolean).join(' ')
}

const BTN = {
  primary: 'bg-brand-600 text-white hover:bg-brand-700 disabled:bg-slate-300',
  secondary: 'bg-white text-slate-800 border border-slate-300 hover:bg-slate-50 disabled:text-slate-400',
  danger: 'bg-white text-red-700 border border-red-300 hover:bg-red-50',
  ghost: 'text-slate-700 hover:bg-slate-100',
}

export function Button({ variant = 'primary', loading, icon: Icon, className, children, ...rest }) {
  return (
    <button
      className={cx(
        'inline-flex min-h-11 items-center justify-center gap-2 rounded-lg px-4 py-2 text-sm font-semibold transition disabled:cursor-not-allowed',
        BTN[variant],
        className,
      )}
      disabled={loading || rest.disabled}
      {...rest}
    >
      {loading ? <Loader2 className="size-4 animate-spin" aria-hidden /> : Icon && <Icon className="size-4" aria-hidden />}
      {children}
    </button>
  )
}

export function Card({ className, children, ...rest }) {
  return (
    <section className={cx('rounded-xl border border-slate-200 bg-white p-4 shadow-sm sm:p-5', className)} {...rest}>
      {children}
    </section>
  )
}

export function PageHeader({ icon: Icon, title, subtitle, children }) {
  return (
    <header className="mb-5 flex flex-wrap items-start justify-between gap-3">
      <div className="flex items-start gap-3">
        {Icon && (
          <span className="mt-0.5 rounded-xl bg-brand-100 p-2.5 text-brand-700">
            <Icon className="size-6" aria-hidden />
          </span>
        )}
        <div>
          <h1 className="text-xl font-bold text-slate-900 sm:text-2xl">{title}</h1>
          {subtitle && <p className="mt-1 max-w-3xl text-sm text-slate-600 sm:text-base">{subtitle}</p>}
        </div>
      </div>
      {children && <div className="flex flex-wrap gap-2">{children}</div>}
    </header>
  )
}

export function Field({ label, hint, error, required, children }) {
  const id = useId()
  const child = typeof children === 'function' ? children(id) : children
  return (
    <div className="space-y-1">
      {label && (
        <label htmlFor={id} className="block text-sm font-medium text-slate-800">
          {label} {required && <span className="text-red-600" aria-hidden>*</span>}
        </label>
      )}
      {child}
      {hint && !error && <p className="text-xs text-slate-500">{hint}</p>}
      {error && (
        <p className="text-xs font-medium text-red-700" role="alert">
          {error}
        </p>
      )}
    </div>
  )
}

const INPUT = 'block w-full min-h-11 rounded-lg border border-slate-300 bg-white px-3 py-2 text-base text-slate-900 placeholder:text-slate-400 focus:border-brand-600 focus:outline-none focus:ring-2 focus:ring-brand-100 aria-[invalid=true]:border-red-500'

export const Input = (p) => <input {...p} className={cx(INPUT, p.className)} />
export const Textarea = (p) => <textarea rows={4} {...p} className={cx(INPUT, p.className)} />
export function Select({ options, placeholder, ...p }) {
  return (
    <select {...p} className={cx(INPUT, p.className)}>
      {placeholder !== undefined && <option value="">{placeholder}</option>}
      {options.map((o) => (
        <option key={o.value} value={o.value}>
          {o.label}
        </option>
      ))}
    </select>
  )
}

const ALERT = {
  info: ['border-blue-200 bg-blue-50 text-blue-900', Info],
  success: ['border-green-200 bg-green-50 text-green-900', CheckCircle2],
  warning: ['border-amber-300 bg-amber-50 text-amber-900', AlertTriangle],
  danger: ['border-red-200 bg-red-50 text-red-900', XCircle],
  unavailable: ['border-slate-300 bg-slate-100 text-slate-800', Info],
}

export function Alert({ tone = 'info', title, children, className }) {
  const [cls, Icon] = ALERT[tone]
  return (
    <div className={cx('flex gap-3 rounded-lg border p-3 text-sm', cls, className)} role={tone === 'danger' ? 'alert' : 'status'}>
      <Icon className="mt-0.5 size-5 shrink-0" aria-hidden />
      <div className="space-y-1">
        {title && <p className="font-semibold">{title}</p>}
        {children && <div>{children}</div>}
      </div>
    </div>
  )
}

export function Spinner({ label }) {
  const { L } = useLang()
  return (
    <div className="flex items-center gap-2 py-6 text-slate-600" role="status">
      <Loader2 className="size-5 animate-spin" aria-hidden /> {label || L('Loading…', 'लोड हो रहा है…')}
    </div>
  )
}

// Shows a normalized API error in the current language, with an optional retry button.
export function ErrorBox({ error, onRetry }) {
  const { L, pickMsg } = useLang()
  if (!error) return null
  const tone = error.code === 'ai_not_configured' || error.status === 503 ? 'unavailable' : 'danger'
  return (
    <Alert tone={tone} title={pickMsg(error)}>
      {error.details && typeof error.details === 'object' && (
        <ul className="list-disc pl-5">
          {Object.entries(error.details).map(([k, v]) => (
            <li key={k}>
              {k}: {String(v)}
            </li>
          ))}
        </ul>
      )}
      {onRetry && (
        <button className="mt-1 font-semibold underline" onClick={onRetry}>
          {L('Try again', 'फिर से कोशिश करें')}
        </button>
      )}
    </Alert>
  )
}

export function EmptyState({ icon: Icon = Info, title, children }) {
  return (
    <div className="flex flex-col items-center rounded-xl border border-dashed border-slate-300 bg-white px-4 py-10 text-center">
      <Icon className="size-10 text-slate-400" aria-hidden />
      <p className="mt-3 font-semibold text-slate-800">{title}</p>
      {children && <div className="mt-1 max-w-md text-sm text-slate-600">{children}</div>}
    </div>
  )
}

export function Tabs({ tabs, value, onChange }) {
  return (
    <div className="mb-4 flex gap-1 overflow-x-auto rounded-lg bg-slate-100 p-1" role="tablist">
      {tabs.map((t) => (
        <button
          key={t.value}
          role="tab"
          aria-selected={value === t.value}
          onClick={() => onChange(t.value)}
          className={cx(
            'flex min-h-10 shrink-0 items-center gap-2 rounded-md px-3 py-2 text-sm font-medium',
            value === t.value ? 'bg-white text-brand-700 shadow-sm' : 'text-slate-600 hover:text-slate-900',
          )}
        >
          {t.icon && <t.icon className="size-4" aria-hidden />}
          {t.label}
        </button>
      ))}
    </div>
  )
}

// Drag-and-drop or click to choose a file. accept: e.g. "image/*,.pdf"
export function FileInput({ accept, onFile, file, hint, capture }) {
  const { L } = useLang()
  const ref = useRef(null)
  const [drag, setDrag] = useState(false)
  return (
    <div
      onDragOver={(e) => {
        e.preventDefault()
        setDrag(true)
      }}
      onDragLeave={() => setDrag(false)}
      onDrop={(e) => {
        e.preventDefault()
        setDrag(false)
        if (e.dataTransfer.files[0]) onFile(e.dataTransfer.files[0])
      }}
      className={cx('rounded-xl border-2 border-dashed p-5 text-center transition', drag ? 'border-brand-600 bg-brand-50' : 'border-slate-300 bg-white')}
    >
      <UploadCloud className="mx-auto size-8 text-slate-400" aria-hidden />
      <p className="mt-2 text-sm text-slate-700">
        {file ? (
          <span className="font-semibold text-slate-900">{file.name}</span>
        ) : (
          L('Drag a file here, or', 'फ़ाइल यहाँ खींचें, या')
        )}
      </p>
      <Button type="button" variant="secondary" className="mt-2" onClick={() => ref.current?.click()}>
        {file ? L('Choose another file', 'दूसरी फ़ाइल चुनें') : L('Choose file', 'फ़ाइल चुनें')}
      </Button>
      <input
        ref={ref}
        type="file"
        className="sr-only"
        accept={accept}
        capture={capture}
        onChange={(e) => e.target.files[0] && onFile(e.target.files[0])}
        aria-label={L('Choose file', 'फ़ाइल चुनें')}
      />
      {hint && <p className="mt-2 text-xs text-slate-500">{hint}</p>}
    </div>
  )
}

// Links to official sites open in a new tab and say so.
export function ExternalLink({ href, children, className }) {
  const { L } = useLang()
  if (!href) return null
  return (
    <a href={href} target="_blank" rel="noopener noreferrer" className={cx('inline-flex items-center gap-1 font-medium text-brand-700 underline underline-offset-2 hover:text-brand-800', className)}>
      {children || href.replace(/^https?:\/\//, '')}
      <ExtIcon className="size-3.5" aria-hidden />
      <span className="sr-only">{L('(opens in a new tab)', '(नए टैब में खुलेगा)')}</span>
    </a>
  )
}

// Shows meta.disclaimer from the API.
export function Disclaimer({ meta }) {
  const { pickMsg } = useLang()
  if (!meta?.disclaimer) return null
  return (
    <p className="mt-3 flex gap-2 rounded-lg bg-slate-100 p-3 text-xs text-slate-600">
      <Info className="size-4 shrink-0" aria-hidden />
      {pickMsg(meta.disclaimer)}
    </p>
  )
}

// Tiny hook for "load data on mount" with loading / error / reload.
export function useAsync() {
  const [state, setState] = useState({ loading: false, error: null, data: null })
  const run = async (fn) => {
    setState((s) => ({ ...s, loading: true, error: null }))
    try {
      const data = await fn()
      setState({ loading: false, error: null, data })
      return data
    } catch (error) {
      setState((s) => ({ ...s, loading: false, error }))
      return undefined
    }
  }
  return [state, run, setState]
}
