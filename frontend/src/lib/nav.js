// The side menu. `auth: true` = needs sign-in. `roles` = only these roles see it.
import {
  AppWindow, Bot, Building2, ClipboardList, FileCheck2, FilePen, FileSearch, Fingerprint, Flag, Gauge, Globe,
  Landmark, LayoutDashboard, Lock, Mic, QrCode, Shield, ShieldCheck, Stamp, Users, Bug,
} from 'lucide-react'

export const NAV = [
  {
    en: 'Home', hi: 'होम',
    items: [{ to: '/dashboard', icon: LayoutDashboard, en: 'My dashboard', hi: 'मेरा डैशबोर्ड', auth: true }],
  },
  {
    en: 'Government services', hi: 'सरकारी सेवाएं',
    items: [
      { to: '/certificates', icon: Landmark, en: 'Certificates', hi: 'प्रमाण पत्र' },
      { to: '/schemes', icon: Gauge, en: 'Schemes & eligibility', hi: 'योजनाएं व पात्रता' },
      { to: '/directory', icon: Building2, en: 'Notary & stamp vendors', hi: 'नोटरी व स्टाम्प विक्रेता' },
      { to: '/drafts', icon: FilePen, en: 'Legal document drafts', hi: 'कानूनी दस्तावेज़ मसौदा', auth: true },
      { to: '/applications', icon: ClipboardList, en: 'Application tracker', hi: 'आवेदन ट्रैकर', auth: true },
    ],
  },
  {
    en: 'AI help', hi: 'AI सहायता',
    items: [
      { to: '/assistant', icon: Bot, en: 'Legal assistant', hi: 'कानूनी सहायक' },
      { to: '/voice', icon: Mic, en: 'Voice assistant', hi: 'आवाज़ सहायक' },
    ],
  },
  {
    en: 'CyberShield', hi: 'साइबर शील्ड',
    items: [
      { to: '/cyber', icon: Shield, en: 'Scam check', hi: 'ठगी जांच' },
      { to: '/cyber/website', icon: Globe, en: 'Fake website check', hi: 'नकली वेबसाइट जांच' },
      { to: '/verify', icon: Stamp, en: 'Stamp & QR check', hi: 'स्टाम्प व QR जांच' },
      { to: '/cyber/document', icon: FileSearch, en: 'Fake document check', hi: 'नकली दस्तावेज़ जांच' },
      { to: '/cyber/malware', icon: Bug, en: 'Malware scan', hi: 'मैलवेयर स्कैन' },
      { to: '/cyber/redact', icon: QrCode, en: 'Hide personal info', hi: 'निजी जानकारी छिपाएं' },
    ],
  },
  {
    en: 'My documents', hi: 'मेरे दस्तावेज़',
    items: [
      { to: '/locker', icon: Lock, en: 'Secure locker', hi: 'सुरक्षित लॉकर', auth: true },
      { to: '/integrity', icon: FileCheck2, en: 'Integrity check', hi: 'अखंडता जांच' },
      { to: '/doctrace', icon: Fingerprint, en: 'DocTrace monitoring', hi: 'DocTrace निगरानी', auth: true },
      { to: '/reports', icon: Flag, en: 'Report misuse', hi: 'दुरुपयोग की शिकायत', auth: true },
    ],
  },
  {
    en: 'Work', hi: 'कार्य',
    items: [
      { to: '/admin', icon: ShieldCheck, en: 'Admin dashboard', hi: 'एडमिन डैशबोर्ड', auth: true, roles: ['admin'] },
      { to: '/notary', icon: Users, en: 'Notary dashboard', hi: 'नोटरी डैशबोर्ड', auth: true, roles: ['notary'] },
      { to: '/vendor', icon: AppWindow, en: 'Vendor dashboard', hi: 'विक्रेता डैशबोर्ड', auth: true, roles: ['vendor'] },
    ],
  },
]
