import { Link } from 'react-router-dom'
import { Compass } from 'lucide-react'
import { useLang } from '../context/LangContext.jsx'
import { EmptyState } from '../components/ui.jsx'

export default function NotFound() {
  const { L } = useLang()
  return (
    <EmptyState icon={Compass} title={L('Page not found', 'पेज नहीं मिला')}>
      <Link to="/" className="font-semibold text-brand-700 underline">
        {L('Go to the home page', 'होम पेज पर जाएं')}
      </Link>
    </EmptyState>
  )
}
