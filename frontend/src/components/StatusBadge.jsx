// ONE place that decides how every status looks. Five tones only:
//   success     – checked and fine (verified, clean, intact)
//   warning     – needs attention (suspicious, pending, check with department)
//   danger      – failed or harmful (dangerous, infected, rejected, not eligible)
//   unavailable – could NOT be checked (scanner/OCR/AI missing, never verified)
//   info        – neutral facts (submitted, unknown)
// Rule: anything we could not check is "unavailable", never green.
import { AlertTriangle, CheckCircle2, CircleSlash, Clock, Info, XCircle } from 'lucide-react'
import { useLang } from '../context/LangContext.jsx'
import { cx } from './ui.jsx'

export const STATUS = {
  // success
  verified: ['success', 'Verified', 'सत्यापित'],
  clean: ['success', 'No malware found', 'कोई मैलवेयर नहीं मिला'],
  intact: ['success', 'Unchanged', 'कोई बदलाव नहीं'],
  official: ['success', 'Official government site', 'आधिकारिक सरकारी साइट'],
  potentially_eligible: ['success', 'May be eligible', 'पात्र हो सकते हैं'],
  approved: ['success', 'Approved', 'स्वीकृत'],
  done: ['success', 'Done', 'पूरा'],
  ok: ['success', 'Working', 'चालू'],
  closed: ['info', 'Closed', 'बंद'],
  safe: ['success', 'No warning signs found', 'कोई चेतावनी संकेत नहीं'],
  verified_recently: ['success', 'Recently verified', 'हाल ही में सत्यापित'],
  needs_reverification: ['warning', 'Needs re-check', 'दोबारा जांच ज़रूरी'],
  // warning
  suspicious: ['warning', 'Suspicious', 'संदिग्ध'],
  check_with_department: ['warning', 'Check with department', 'विभाग से पुष्टि करें'],
  pending: ['warning', 'Pending', 'लंबित'],
  in_review: ['warning', 'In review', 'जांच में'],
  reviewing: ['warning', 'Being reviewed', 'समीक्षा में'],
  stale: ['warning', 'Needs re-check', 'दोबारा जांच ज़रूरी'],
  open: ['warning', 'Open', 'खुला'],
  running: ['warning', 'Running', 'चल रहा है'],
  needs_consent: ['warning', 'Needs your consent', 'आपकी सहमति ज़रूरी'],
  // danger
  dangerous: ['danger', 'Dangerous', 'खतरनाक'],
  infected: ['danger', 'Malware found', 'मैलवेयर मिला'],
  not_eligible: ['danger', 'Not eligible', 'पात्र नहीं'],
  rejected: ['danger', 'Rejected', 'अस्वीकृत'],
  error: ['danger', 'Failed', 'विफल'],
  failed: ['danger', 'Failed', 'विफल'],
  changed: ['danger', 'Changed / different', 'बदला हुआ / अलग'],
  // unavailable
  unavailable: ['unavailable', 'Not checked – service unavailable', 'जांच नहीं हुई – सेवा उपलब्ध नहीं'],
  not_configured: ['unavailable', 'Not set up', 'चालू नहीं'],
  not_installed: ['unavailable', 'Not installed', 'इंस्टॉल नहीं'],
  unreachable: ['unavailable', 'Not reachable', 'पहुंच से बाहर'],
  unsupported: ['unavailable', 'Not supported for this file', 'इस फ़ाइल के लिए नहीं'],
  unverified: ['unavailable', 'Not yet verified', 'अभी सत्यापित नहीं'],
  never_verified: ['unavailable', 'Not yet verified', 'अभी सत्यापित नहीं'],
  not_checked: ['unavailable', 'Not checked', 'जांच नहीं हुई'],
  blocked: ['unavailable', 'Blocked by settings', 'सेटिंग से बंद'],
  // info
  unknown: ['info', 'Not enough information', 'पर्याप्त जानकारी नहीं'],
  submitted: ['info', 'Submitted', 'जमा किया'],
  draft: ['info', 'Draft', 'मसौदा'],
}

const TONE = {
  success: ['bg-green-100 text-green-800 ring-green-600/20', CheckCircle2],
  warning: ['bg-amber-100 text-amber-900 ring-amber-600/30', AlertTriangle],
  danger: ['bg-red-100 text-red-800 ring-red-600/20', XCircle],
  unavailable: ['bg-slate-200 text-slate-700 ring-slate-500/20', CircleSlash],
  info: ['bg-blue-50 text-blue-800 ring-blue-600/20', Info],
}

export function toneOf(status) {
  return STATUS[status]?.[0] || (status?.startsWith?.('unreachable') ? 'unavailable' : 'info')
}

export function StatusBadge({ status, label, size = 'sm' }) {
  const { L } = useLang()
  const key = status?.startsWith?.('unreachable') ? 'unreachable' : status
  const [tone, en, hi] = STATUS[key] || ['info', String(status ?? '—'), String(status ?? '—')]
  const [cls, Icon] = TONE[tone]
  const Ico = key === 'pending' || key === 'running' ? Clock : Icon
  return (
    <span
      className={cx(
        'inline-flex items-center gap-1 rounded-full font-semibold ring-1 ring-inset',
        size === 'lg' ? 'px-3 py-1.5 text-sm' : 'px-2 py-0.5 text-xs',
        cls,
      )}
    >
      <Ico className={size === 'lg' ? 'size-4' : 'size-3.5'} aria-hidden />
      {label || L(en, hi)}
    </span>
  )
}
