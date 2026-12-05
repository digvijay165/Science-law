// Shared view of POST /cyber/document results: malware scan + image/PDF analysis.
import { useLang } from '../context/LangContext.jsx'
import { Alert } from './ui.jsx'
import { ResultPanel } from './ResultPanel.jsx'
import { StatusBadge } from './StatusBadge.jsx'
import { here } from '../lib/site.js'

export function MalwareResult({ scan }) {
  const { L } = useLang()
  if (!scan) return null
  const text = {
    clean: [L('ClamAV scanned this file and found no known malware.', 'ClamAV ने फ़ाइल स्कैन की और कोई ज्ञात मैलवेयर नहीं मिला।'), 'success'],
    infected: [L(`Malware found: ${scan.detail}. Do not open this file. Delete it.`, `मैलवेयर मिला: ${scan.detail}। यह फ़ाइल न खोलें। इसे हटा दें।`), 'danger'],
    unavailable: [here(L, ['NOT scanned: the virus scanner (ClamAV) is not running on this computer. This file has not been checked for malware.', 'स्कैन नहीं हुआ: इस कंप्यूटर पर वायरस स्कैनर (ClamAV) नहीं चल रहा। फ़ाइल की मैलवेयर जांच नहीं हुई।'], ['NOT scanned: the virus scanner (ClamAV) is not running on the server. This file has not been checked for malware.', 'स्कैन नहीं हुआ: सर्वर पर वायरस स्कैनर (ClamAV) नहीं चल रहा। फ़ाइल की मैलवेयर जांच नहीं हुई।']), 'unavailable'],
    error: [L(`The scan failed: ${scan.detail}. The file has not been checked.`, `स्कैन विफल: ${scan.detail}। फ़ाइल की जांच नहीं हुई।`), 'danger'],
  }[scan.status] || [scan.detail, 'info']
  return (
    <Alert tone={text[1]} title={<span className="flex flex-wrap items-center gap-2">{L('Malware scan', 'मैलवेयर स्कैन')} <StatusBadge status={scan.status === 'error' ? 'failed' : scan.status} /></span>}>
      {text[0]}
      {scan.status === 'clean' && <p className="mt-1 text-xs">{L('A clean scan only means no KNOWN malware was found.', 'साफ़ स्कैन का मतलब केवल यह है कि कोई ज्ञात मैलवेयर नहीं मिला।')}</p>}
    </Alert>
  )
}

export function DocAnalysis({ data, meta }) {
  const { L, pickMsg } = useLang()
  const a = data.analysis
  return (
    <div className="space-y-4">
      <MalwareResult scan={data.malwareScan} />
      <ResultPanel result={a} title={a.kind === 'pdf' ? L('PDF structure check', 'PDF संरचना जांच') : L('Image check', 'छवि जांच')}>
        {a.ela && (
          <div className="mt-4 rounded-lg bg-slate-50 p-3 text-sm">
            <p className="font-semibold">{L('Error level analysis (editing hints)', 'त्रुटि-स्तर विश्लेषण (बदलाव के संकेत)')}</p>
            <p>{a.ela.suspicious ? L('Some areas compress differently from the rest – a possible sign of editing.', 'कुछ हिस्से बाकी से अलग तरह से कंप्रेस होते हैं – बदलाव का संभावित संकेत।') : L('No unusual areas found.', 'कोई असामान्य हिस्सा नहीं मिला।')}</p>
            <p className="text-xs text-slate-500">{L('Hot areas', 'असामान्य हिस्से')}: {(a.ela.hotBlockRatio * 100).toFixed(1)}%</p>
          </div>
        )}
        {a.metadata && Object.keys(a.metadata).length > 0 && (
          <details className="mt-4 text-sm">
            <summary className="cursor-pointer font-semibold">{L('File details (metadata)', 'फ़ाइल विवरण (मेटाडेटा)')}</summary>
            <dl className="mt-2 grid grid-cols-2 gap-x-4 gap-y-1">
              {Object.entries(a.metadata).map(([k, v]) => (
                <div key={k} className="contents"><dt className="text-slate-500">{k}</dt><dd className="break-all">{String(v)}</dd></div>
              ))}
            </dl>
          </details>
        )}
        {a.note && <p className="mt-4 rounded-lg bg-amber-50 p-3 text-sm text-amber-900">{pickMsg(a.note)}</p>}
        {meta?.disclaimer && <p className="mt-2 text-xs text-slate-500">{pickMsg(meta.disclaimer)}</p>}
      </ResultPanel>
    </div>
  )
}
