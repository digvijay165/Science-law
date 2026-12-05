// Wrap pages that need a signed-in user (and optionally specific roles).
import { Navigate, useLocation } from 'react-router-dom'
import { ShieldAlert } from 'lucide-react'
import { useAuth } from '../context/AuthContext.jsx'
import { useLang } from '../context/LangContext.jsx'
import { EmptyState, Spinner } from './ui.jsx'

export function RequireAuth({ roles, children }) {
  const { user, ready } = useAuth()
  const { L } = useLang()
  const loc = useLocation()
  if (!ready) return <Spinner />
  if (!user) return <Navigate to={`/login?next=${encodeURIComponent(loc.pathname + loc.search)}`} replace />
  if (roles && !roles.includes(user.role)) {
    return (
      <EmptyState icon={ShieldAlert} title={L('You do not have access to this page', 'आपको इस पेज की अनुमति नहीं है')}>
        {L('This page is only for: ', 'यह पेज केवल इनके लिए है: ') + roles.join(', ')}
      </EmptyState>
    )
  }
  return children
}
