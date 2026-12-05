// Asks the user before anything is sent to a service outside this computer.
import { Globe } from 'lucide-react'
import { useLang } from '../context/LangContext.jsx'

export function ConsentBox({ provider, checked, onChange, what }) {
  const { L } = useLang()
  return (
    <label className="flex cursor-pointer gap-3 rounded-lg border border-amber-300 bg-amber-50 p-3 text-sm text-amber-950">
      <input type="checkbox" className="mt-1 size-5 shrink-0" checked={checked} onChange={(e) => onChange(e.target.checked)} />
      <span>
        <span className="flex items-center gap-1 font-semibold">
          <Globe className="size-4" aria-hidden /> {L('This uses an online service', 'यह एक ऑनलाइन सेवा का उपयोग करता है')} ({provider})
        </span>
        {what ||
          L(
            'Your text will be sent to this service outside your computer. Aadhaar, PAN, phone and account numbers are hidden first. Tick to agree.',
            'आपका टेक्स्ट आपके कंप्यूटर से बाहर इस सेवा को भेजा जाएगा। आधार, PAN, फ़ोन और खाता नंबर पहले छिपा दिए जाते हैं। सहमति के लिए टिक करें।',
          )}
      </span>
    </label>
  )
}
