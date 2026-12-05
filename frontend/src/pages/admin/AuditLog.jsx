import { useEffect, useState } from 'react'
import { useLang } from '../../context/LangContext.jsx'
import { api } from '../../lib/api.js'
import { fmtDateTime } from '../../lib/format.js'
import { Button, Card, ErrorBox, Input, Spinner } from '../../components/ui.jsx'

const PAGE = 50

export default function AuditLog() {
  const { L, lang } = useLang()
  const [action, setAction] = useState('')
  const [offset, setOffset] = useState(0)
  const [list, setList] = useState(null)
  const [error, setError] = useState(null)
  const load = () => {
    setError(null)
    setList(null)
    api.get('/admin/audit', { action: action.trim() || undefined, limit: PAGE, offset }).then((r) => setList(r.data)).catch(setError)
  }
  useEffect(load, [offset])

  return (
    <Card>
      <form className="flex flex-wrap items-end gap-2" onSubmit={(e) => { e.preventDefault(); if (offset) setOffset(0); else load() }}>
        <label className="text-sm font-medium">{L('Action starts with', 'कार्य इससे शुरू होता है')}
          <Input className="mt-1" value={action} onChange={(e) => setAction(e.target.value)} placeholder="auth.login" />
        </label>
        <Button type="submit" variant="secondary">{L('Filter', 'छांटें')}</Button>
      </form>
      <ErrorBox error={error} onRetry={load} />
      {!list && !error && <Spinner />}
      <div className="mt-3 overflow-x-auto">
        <table className="w-full min-w-[720px] text-left text-sm">
          <thead className="text-xs uppercase text-slate-500">
            <tr><th className="py-2">{L('When', 'कब')}</th><th>{L('Action', 'कार्य')}</th><th>{L('Target', 'लक्ष्य')}</th><th>{L('By user', 'किसने')}</th><th>IP</th></tr>
          </thead>
          <tbody className="divide-y divide-slate-100 font-mono text-xs">
            {list?.map((a) => (
              <tr key={a.id}>
                <td className="py-1.5 font-sans">{fmtDateTime(a.createdAt, lang)}</td>
                <td>{a.action}</td>
                <td>{a.targetType}{a.targetId && `:${a.targetId.slice(0, 8)}`}</td>
                <td>{a.actorUserId?.slice(0, 8) || '—'}</td>
                <td>{a.ip}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <div className="mt-3 flex gap-2">
        <Button variant="secondary" disabled={offset === 0} onClick={() => setOffset(Math.max(0, offset - PAGE))}>{L('Newer', 'नए')}</Button>
        <Button variant="secondary" disabled={!list || list.length < PAGE} onClick={() => setOffset(offset + PAGE)}>{L('Older', 'पुराने')}</Button>
      </div>
    </Card>
  )
}
