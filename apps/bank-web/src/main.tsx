import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import './index.css'
import App from './App.tsx'
import { PayPage } from './pay/PayPage.tsx'

// The payment page is public: the customer arrives from the PSP without a bank login.
const isPayPage = window.location.pathname.startsWith('/pay/')

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    {isPayPage ? <PayPage /> : <App />}
  </StrictMode>,
)
