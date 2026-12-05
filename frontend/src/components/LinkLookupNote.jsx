// Shown wherever a link may be checked against an outside service. It only appears when an
// admin has turned Safe Browsing or RDAP on; by default nothing leaves this computer.
import { useCapabilities } from '../context/CapabilitiesContext.jsx'
import { useLang } from '../context/LangContext.jsx'

export function LinkLookupNote() {
  const { L } = useLang()
  const { caps } = useCapabilities()
  if (!caps?.safeBrowsing && !caps?.domainAge) return null
  return (
    <p className="mt-2 text-xs text-amber-800">
      {caps.safeBrowsing && L('Links are sent to Google Safe Browsing to compare with its list of dangerous sites. ', 'लिंक Google Safe Browsing को भेजे जाते हैं ताकि खतरनाक साइटों की सूची से मिलाया जा सके। ')}
      {caps.domainAge && L('Domain names are sent to rdap.org to look up their age. ', 'डोमेन की आयु जानने के लिए डोमेन नाम rdap.org को भेजे जाते हैं। ')}
      {L('Do not check links that contain your personal details.', 'ऐसे लिंक न जांचें जिनमें आपकी निजी जानकारी हो।')}
    </p>
  )
}
