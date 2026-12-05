// All pages and their addresses. Pages wrapped in <RequireAuth> need sign-in.
import { Route, Routes } from 'react-router-dom'
import Layout from './components/Layout.jsx'
import { RequireAuth } from './components/RequireAuth.jsx'

import Landing from './pages/Landing.jsx'
import Login from './pages/auth/Login.jsx'
import Register from './pages/auth/Register.jsx'
import SelectState from './pages/SelectState.jsx'
import Dashboard from './pages/Dashboard.jsx'
import NotFound from './pages/NotFound.jsx'

import Certificates from './pages/gov/Certificates.jsx'
import CertificateDetail from './pages/gov/CertificateDetail.jsx'
import Schemes from './pages/gov/Schemes.jsx'
import SchemeDetail from './pages/gov/SchemeDetail.jsx'
import Directory from './pages/gov/Directory.jsx'
import Drafts from './pages/gov/Drafts.jsx'
import Applications from './pages/gov/Applications.jsx'

import Assistant from './pages/Assistant.jsx'
import Voice from './pages/Voice.jsx'

import CyberHome from './pages/cyber/CyberHome.jsx'
import Website from './pages/cyber/Website.jsx'
import Verify from './pages/cyber/Verify.jsx'
import DocumentCheck from './pages/cyber/DocumentCheck.jsx'
import Malware from './pages/cyber/Malware.jsx'
import Redact from './pages/cyber/Redact.jsx'

import Locker from './pages/docs/Locker.jsx'
import Integrity from './pages/docs/Integrity.jsx'
import DocTrace from './pages/docs/DocTrace.jsx'
import Reports from './pages/docs/Reports.jsx'

import Admin from './pages/admin/Admin.jsx'
import PartnerDashboard from './pages/partner/PartnerDashboard.jsx'

const auth = (el, roles) => <RequireAuth roles={roles}>{el}</RequireAuth>

export default function App() {
  return (
    <Routes>
      <Route element={<Layout />}>
        <Route index element={<Landing />} />
        <Route path="login" element={<Login />} />
        <Route path="register" element={<Register />} />
        <Route path="select-state" element={<SelectState />} />
        <Route path="dashboard" element={auth(<Dashboard />)} />

        <Route path="certificates" element={<Certificates />} />
        <Route path="certificates/:id" element={<CertificateDetail />} />
        <Route path="schemes" element={<Schemes />} />
        <Route path="schemes/:id" element={<SchemeDetail />} />
        <Route path="directory" element={<Directory />} />
        <Route path="drafts" element={auth(<Drafts />)} />
        <Route path="applications" element={auth(<Applications />)} />

        <Route path="assistant" element={<Assistant />} />
        <Route path="voice" element={<Voice />} />

        <Route path="cyber" element={<CyberHome />} />
        <Route path="cyber/website" element={<Website />} />
        <Route path="verify" element={<Verify />} />
        <Route path="cyber/document" element={<DocumentCheck />} />
        <Route path="cyber/malware" element={<Malware />} />
        <Route path="cyber/redact" element={<Redact />} />

        <Route path="locker" element={auth(<Locker />)} />
        <Route path="integrity" element={<Integrity />} />
        <Route path="doctrace" element={auth(<DocTrace />)} />
        <Route path="reports" element={auth(<Reports />)} />

        <Route path="admin" element={auth(<Admin />, ['admin'])} />
        <Route path="notary" element={auth(<PartnerDashboard kind="notary" />, ['notary'])} />
        <Route path="vendor" element={auth(<PartnerDashboard kind="stamp_vendor" />, ['vendor'])} />
        <Route path="*" element={<NotFound />} />
      </Route>
    </Routes>
  )
}
