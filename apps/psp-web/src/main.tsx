import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { AuthProvider } from 'react-oidc-context'
import './index.css'
import App from './App.tsx'
import { PayPage } from './pay/PayPage.tsx'
import { RequireAuth } from './auth/RequireAuth.tsx'
import { removeLoginParamsFromUrl, userManager } from './auth/userManager.ts'

// The payment page is public (customers have no account), so it is rendered outside AuthProvider.
const isPayPage = window.location.pathname.startsWith('/pay/')

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    {isPayPage ? (
      <PayPage />
    ) : (
      <AuthProvider userManager={userManager} onSigninCallback={removeLoginParamsFromUrl}>
        <RequireAuth roles={['super-admin', 'merchant']}>
          <App />
        </RequireAuth>
      </AuthProvider>
    )}
  </StrictMode>,
)