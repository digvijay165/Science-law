// Shows a CyberShield result: { score, verdict, reasons[] } with a clear headline.
import { useLang } from '../context/LangContext.jsx'
import { StatusBadge, toneOf } from './StatusBadge.jsx'
import { cx } from './ui.jsx'

const HEAD = {
  dangerous: ['Very likely a scam or harmful. Do not click, pay or share anything.', 'बहुत संभव है कि यह ठगी या हानिकारक है। कुछ भी क्लिक, भुगतान या साझा न करें।'],
  suspicious: ['Warning signs found. Check through an official source before acting.', 'चेतावनी के संकेत मिले। कुछ करने से पहले आधिकारिक स्रोत से जांचें।'],
  unknown: ['Not enough signs either way. Stay careful.', 'किसी भी ओर पर्याप्त संकेत नहीं। सावधान रहें।'],
  safe: ['No warning signs found by our checks. This does not prove it is genuine.', 'हमारी जांच में कोई चेतावनी संकेत नहीं मिला। इससे यह असली साबित नहीं होता।'],
}

const BAR = { success: 'bg-green-600', warning: 'bg-amber-500', danger: 'bg-red-600', unavailable: 'bg-slate-400', info: 'bg-blue-500' }
const BORDER = { success: 'border-green-300', warning: 'border-amber-300', danger: 'border-red-300', unavailable: 'border-slate-300', info: 'border-blue-200' }

export function ResultPanel({ result, title, children }) {
  const { L } = useLang()
  if (!result) return null
  const tone = toneOf(result.verdict)
  const head = HEAD[result.verdict]
  return (
    <div className={cx('rounded-xl border-2 bg-white p-4 sm:p-5', BORDER[tone])} aria-live="polite">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h2 className="text-lg font-bold text-slate-900">{title || L('Result', 'परिणाम')}</h2>
        <StatusBadge status={result.verdict} size="lg" />
      </div>
      {head && <p className="mt-2 font-medium text-slate-800">{L(head[0], head[1])}</p>}
      {typeof result.score === 'number' && (
        <div className="mt-3">
          <div className="flex justify-between text-xs text-slate-600">
            <span>{L('Risk score', 'जोखिम स्कोर')}</span>
            <span>{result.score} / 100</span>
          </div>
          <div className="mt-1 h-2 rounded-full bg-slate-200" role="meter" aria-valuemin={0} aria-valuemax={100} aria-valuenow={result.score}>
            <div className={cx('h-2 rounded-full', BAR[tone])} style={{ width: `${Math.max(3, result.score)}%` }} />
          </div>
        </div>
      )}
      <ReasonList reasons={result.reasons} />
      {children}
    </div>
  )
}

export function ReasonList({ reasons }) {
  const { L, pickMsg } = useLang()
  if (!reasons?.length) return null
  return (
    <div className="mt-4">
      <h3 className="text-sm font-semibold text-slate-700">{L('Why', 'क्यों')}</h3>
      <ul className="mt-1 space-y-1.5">
        {reasons.map((r, i) => (
          <li key={r.code + i} className="flex gap-2 text-sm text-slate-800">
            <span className={cx('mt-1.5 size-2 shrink-0 rounded-full', r.weight >= 30 ? 'bg-red-500' : r.weight > 0 ? 'bg-amber-500' : 'bg-slate-400')} aria-hidden />
            {pickMsg(r)}
          </li>
        ))}
      </ul>
    </div>
  )
}
