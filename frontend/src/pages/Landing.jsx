import { Link } from 'react-router-dom'
import { Bot, Building2, FilePen, Fingerprint, Gauge, Landmark, Lock, Mic, Shield, Stamp, WifiOff } from 'lucide-react'
import { useLang } from '../context/LangContext.jsx'
import { useAuth } from '../context/AuthContext.jsx'
import { HOSTED } from '../lib/site.js'

const FEATURES = [
  { to: '/certificates', icon: Landmark, en: 'Certificate finder', hi: 'प्रमाण पत्र खोजें', den: 'Documents, steps and official links for income, caste and domicile certificates.', dhi: 'आय, जाति व मूल निवास प्रमाण पत्र के दस्तावेज़, चरण और आधिकारिक लिंक।' },
  { to: '/schemes', icon: Gauge, en: 'Scheme finder', hi: 'योजना खोजें', den: 'See which schemes you may qualify for, with reasons.', dhi: 'देखें कि आप किन योजनाओं के पात्र हो सकते हैं, कारणों सहित।' },
  { to: '/cyber', icon: Shield, en: 'CyberShield', hi: 'साइबर शील्ड', den: 'Check suspicious messages, links and QR codes before you act.', dhi: 'कुछ करने से पहले संदिग्ध संदेश, लिंक और QR कोड जांचें।' },
  { to: '/drafts', icon: FilePen, en: 'Document drafts', hi: 'दस्तावेज़ मसौदे', den: 'Affidavits and declarations in Hindi or English, to take to a notary.', dhi: 'हिंदी या अंग्रेज़ी में शपथ पत्र और घोषणा पत्र, नोटरी के पास ले जाने हेतु।' },
  { to: '/locker', icon: Lock, en: 'Secure locker', hi: 'सुरक्षित लॉकर', den: HOSTED ? 'Keep your documents encrypted, with expiry reminders.' : 'Keep your documents encrypted on this computer, with expiry reminders.', dhi: HOSTED ? 'अपने दस्तावेज़ एन्क्रिप्ट करके रखें, समाप्ति अनुस्मारक के साथ।' : 'अपने दस्तावेज़ इस कंप्यूटर पर एन्क्रिप्ट करके रखें, समाप्ति अनुस्मारक के साथ।' },
  { to: '/doctrace', icon: Fingerprint, en: 'DocTrace', hi: 'DocTrace', den: 'Find copies of your documents in sources the admin has registered.', dhi: 'एडमिन द्वारा जोड़े गए स्रोतों में अपने दस्तावेज़ों की कॉपी खोजें।' },
  { to: '/directory', icon: Building2, en: 'Notaries & stamp vendors', hi: 'नोटरी व स्टाम्प विक्रेता', den: 'Verified listings near you.', dhi: 'आपके पास के सत्यापित नाम।' },
  { to: '/verify', icon: Stamp, en: 'Stamp & QR check', hi: 'स्टाम्प व QR जांच', den: 'Check what a QR code really does and how to verify a stamp paper.', dhi: 'जानें कि QR कोड असल में क्या करता है और स्टाम्प पेपर कैसे जांचें।' },
  { to: '/voice', icon: Mic, en: 'Voice help', hi: 'आवाज़ से मदद', den: 'Ask in Hindi or English by speaking.', dhi: 'हिंदी या अंग्रेज़ी में बोलकर पूछें।' },
]

export default function Landing() {
  const { L } = useLang()
  const { user } = useAuth()
  return (
    <div className="space-y-8">
      <section className="rounded-2xl bg-gradient-to-br from-brand-700 to-brand-600 p-6 text-white sm:p-10">
        <p className="text-sm font-semibold uppercase tracking-wide text-blue-100">{L('For citizens of Rajasthan', 'राजस्थान के नागरिकों के लिए')}</p>
        <h1 className="mt-2 max-w-3xl text-3xl font-bold leading-tight sm:text-4xl">
          {L('Government services, legal help and scam protection – in simple words.', 'सरकारी सेवाएं, कानूनी मदद और ठगी से सुरक्षा – आसान शब्दों में।')}
        </h1>
        <p className="mt-3 max-w-2xl text-blue-100">
          {L(
            'Find certificates and schemes, prepare drafts, keep documents safe and check suspicious messages. Available in Hindi and English.',
            'प्रमाण पत्र और योजनाएं खोजें, मसौदे तैयार करें, दस्तावेज़ सुरक्षित रखें और संदिग्ध संदेश जांचें। हिंदी और अंग्रेज़ी में।',
          )}
        </p>
        <div className="mt-6 flex flex-wrap gap-3">
          {user ? (
            <Link to="/dashboard" className="rounded-lg bg-white px-5 py-3 font-semibold text-brand-700 hover:bg-blue-50">
              {L('Open my dashboard', 'मेरा डैशबोर्ड खोलें')}
            </Link>
          ) : (
            <>
              <Link to="/register" className="rounded-lg bg-white px-5 py-3 font-semibold text-brand-700 hover:bg-blue-50">
                {L('Create free account', 'मुफ़्त खाता बनाएं')}
              </Link>
              <Link to="/login" className="rounded-lg border border-white/60 px-5 py-3 font-semibold text-white hover:bg-white/10">
                {L('Sign in', 'लॉग इन')}
              </Link>
            </>
          )}
          <Link to="/cyber" className="rounded-lg border border-white/60 px-5 py-3 font-semibold text-white hover:bg-white/10">
            {L('Check a suspicious message', 'संदिग्ध संदेश जांचें')}
          </Link>
        </div>
      </section>

      <section>
        <h2 className="mb-3 text-lg font-bold text-slate-900">{L('What you can do', 'आप क्या कर सकते हैं')}</h2>
        <ul className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
          {FEATURES.map((f) => (
            <li key={f.to}>
              <Link to={f.to} className="flex h-full gap-3 rounded-xl border border-slate-200 bg-white p-4 hover:border-brand-600 hover:shadow">
                <f.icon className="size-7 shrink-0 text-brand-600" aria-hidden />
                <span>
                  <span className="block font-semibold text-slate-900">{L(f.en, f.hi)}</span>
                  <span className="text-sm text-slate-600">{L(f.den, f.dhi)}</span>
                </span>
              </Link>
            </li>
          ))}
        </ul>
      </section>

      <section className="grid gap-3 md:grid-cols-3">
        {[
          [WifiOff, 'Private by design', 'निजता पहले', HOSTED ? 'Files are stored encrypted. Personal numbers are hidden before any outside AI sees text, and you are always asked first.' : 'Runs on this computer. Files are encrypted locally. Online services are optional and always ask first.', HOSTED ? 'फ़ाइलें एन्क्रिप्ट करके रखी जाती हैं। किसी बाहरी AI को टेक्स्ट भेजने से पहले निजी नंबर छिपाए जाते हैं और आपसे हमेशा पहले पूछा जाता है।' : 'यह इसी कंप्यूटर पर चलता है। फ़ाइलें स्थानीय रूप से एन्क्रिप्ट होती हैं। ऑनलाइन सेवाएं वैकल्पिक हैं और पहले पूछती हैं।'],
          [Bot, 'Honest answers', 'ईमानदार जवाब', 'We never call a draft legally valid, never notarise, and never guarantee eligibility.', 'हम मसौदे को कभी कानूनी रूप से मान्य नहीं कहते, नोटरी नहीं करते और पात्रता की गारंटी नहीं देते।'],
          [Shield, 'Clear results', 'साफ़ परिणाम', 'Every check says if it was verified, suspicious, failed – or could not be checked.', 'हर जांच बताती है कि वह सत्यापित है, संदिग्ध है, विफल है – या जांच नहीं हो सकी।'],
        ].map(([Icon, en, hi, den, dhi]) => (
          <div key={en} className="rounded-xl border border-slate-200 bg-white p-4">
            <Icon className="size-6 text-brand-600" aria-hidden />
            <p className="mt-2 font-semibold">{L(en, hi)}</p>
            <p className="text-sm text-slate-600">{L(den, dhi)}</p>
          </div>
        ))}
      </section>
    </div>
  )
}
