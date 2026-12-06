import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { BrowserRouter } from 'react-router-dom'
import './index.css'
import App from './App.jsx'
import { LangProvider } from './context/LangContext.jsx'
import { AuthProvider } from './context/AuthContext.jsx'
import { CapabilitiesProvider } from './context/CapabilitiesContext.jsx'

createRoot(document.getElementById('root')).render(
  <StrictMode>
    {/* BASE_URL is '/' normally and '/Science-law/' on GitHub Pages (see VITE_BASE). */}
    <BrowserRouter basename={import.meta.env.BASE_URL.replace(/\/+$/, '') || '/'}>
      <LangProvider>
        <AuthProvider>
          <CapabilitiesProvider>
            <App />
          </CapabilitiesProvider>
        </AuthProvider>
      </LangProvider>
    </BrowserRouter>
  </StrictMode>,
)
