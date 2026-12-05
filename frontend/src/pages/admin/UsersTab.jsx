import { useEffect, useState } from 'react'
import { useAuth } from '../../context/AuthContext.jsx'
import { useLang } from '../../context/LangContext.jsx'
import { api } from '../../lib/api.js'
import { fmtDate } from '../../lib/format.js'
import { Card, ErrorBox, Select, Spinner } from '../../components/ui.jsx'

const ROLES = ['user', 'notary', 'vendor', 'admin']

export default function UsersTab() {
  const { L, lang } = useLang()
  const { user: me } = useAuth()
  const [role, setRole] = useState('')
  const [list, setList] = useState(null)
  const [error, setError] = useState(null)
  const load = () => {
    setError(null)
    api.get('/admin/users', { role: role || undefined, limit: 100 }).then((r) => setList(r.data)).catch(setError)
  }
  useEffect(load, [role])
  const roleLabel = (r) => ({ user: L('Citizen', 'नागरिक'), notary: L('Notary', 'नोटरी'), vendor: L('Stamp vendor', 'स्टाम्प विक्रेता'), admin: L('Admin', 'एडमिन') })[r]
  const change = async (fn) => {
    setError(null)
    try {
      await fn()
      load()
    } catch (e) {
      setError(e)
    }
  }

  return (
    <Card>
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h2 className="font-bold">{L('Users', 'उपयोगकर्ता')}</h2>
        <Select aria-label={L('Filter by role', 'भूमिका से छांटें')} className="!w-auto" value={role} onChange={(e) => setRole(e.target.value)}
          placeholder={L('All roles', 'सभी भूमिकाएं')} options={ROLES.map((r) => ({ value: r, label: roleLabel(r) }))} />
      </div>
      <ErrorBox error={error} onRetry={load} />
      {!list && !error && <Spinner />}
      <div className="mt-3 overflow-x-auto">
        <table className="w-full min-w-[640px] text-left text-sm">
          <thead className="text-xs uppercase text-slate-500">
            <tr><th className="py-2">{L('Name', 'नाम')}</th><th>{L('Role', 'भूमिका')}</th><th>{L('Joined', 'जुड़े')}</th><th>{L('Account', 'खाता')}</th></tr>
          </thead>
          <tbody className="divide-y divide-slate-100">
            {list?.map((u) => (
              <tr key={u.id}>
                <td className="py-2"><p className="font-medium">{u.fullName}</p><p className="text-xs text-slate-500">{u.email}</p></td>
                <td>
                  <Select aria-label={L('Role', 'भूमिका')} className="!w-auto !py-1" disabled={u.id === me.id} value={u.role}
                    onChange={(e) => confirm(L(`Change ${u.fullName}'s role to ${roleLabel(e.target.value)}?`, `${u.fullName} की भूमिका ${roleLabel(e.target.value)} करें?`)) && change(() => api.patch(`/admin/users/${u.id}/role`, { role: e.target.value }))}
                    options={ROLES.map((r) => ({ value: r, label: roleLabel(r) }))} />
                </td>
                <td>{fmtDate(u.createdAt, lang)}</td>
                <td>
                  <label className="inline-flex items-center gap-2">
                    <input type="checkbox" className="size-4" disabled={u.id === me.id} checked={u.isActive}
                      onChange={(e) => change(() => api.patch(`/admin/users/${u.id}/active`, { active: e.target.checked }))} />
                    {u.isActive ? L('Active', 'सक्रिय') : L('Disabled', 'बंद')}
                  </label>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <p className="mt-2 text-xs text-slate-500">{L('You cannot change your own role or disable your own account here.', 'आप यहाँ अपनी भूमिका या खाता नहीं बदल सकते।')}</p>
    </Card>
  )
}
