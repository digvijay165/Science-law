// Admin dashboard. Every tab talks to a /admin/* endpoint; the backend checks the
// admin role again on every request, so hiding this page is not the only protection.
import { useState } from 'react'
import { Activity, BrainCircuit, Fingerprint, ListChecks, ScrollText, Settings2, Users } from 'lucide-react'
import { useLang } from '../../context/LangContext.jsx'
import { PageHeader, Tabs } from '../../components/ui.jsx'
import Overview from './Overview.jsx'
import AISettings from './AISettings.jsx'
import VerifyQueue from './VerifyQueue.jsx'
import UsersTab from './UsersTab.jsx'
import DocTraceAdmin from './DocTraceAdmin.jsx'
import AuditLog from './AuditLog.jsx'

const VIEWS = { overview: Overview, ai: AISettings, verify: VerifyQueue, users: UsersTab, doctrace: DocTraceAdmin, audit: AuditLog }

export default function Admin() {
  const { L } = useLang()
  const [tab, setTab] = useState('overview')
  const tabs = [
    { value: 'overview', label: L('Overview', 'सारांश'), icon: Activity },
    { value: 'ai', label: L('AI settings', 'AI सेटिंग'), icon: BrainCircuit },
    { value: 'verify', label: L('Verification queue', 'सत्यापन कतार'), icon: ListChecks },
    { value: 'users', label: L('Users', 'उपयोगकर्ता'), icon: Users },
    { value: 'doctrace', label: 'DocTrace', icon: Fingerprint },
    { value: 'audit', label: L('Audit log', 'ऑडिट लॉग'), icon: ScrollText },
  ]
  const View = VIEWS[tab]
  return (
    <div>
      <PageHeader icon={Settings2} title={L('Admin dashboard', 'एडमिन डैशबोर्ड')}
        subtitle={L('Check services, configure AI, verify listings and review reports. Every action is recorded in the audit log.', 'सेवाएं जांचें, AI सेट करें, लिस्टिंग सत्यापित करें, शिकायतें देखें। हर कार्य ऑडिट लॉग में दर्ज होता है।')} />
      <Tabs value={tab} onChange={setTab} tabs={tabs} />
      <View />
    </div>
  )
}
