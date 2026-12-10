import { useEffect, useState } from 'react'
import { useAuth } from 'react-oidc-context'
import { apiFetch } from './api/apiFetch'
import type { CurrentUser } from './api/types'
import { ErrorText } from './components/ui'
import { AppShell, type PageId } from './layout/AppShell'
import { HistoryPage } from './pages/HistoryPage'
import { PaymentResultPage, type PaymentResult } from './pages/PaymentResultPage'
import { SessionsPage } from './pages/SessionsPage'
import { VehiclesPage } from './pages/VehiclesPage'
import { ZonesPage } from './pages/ZonesPage'

// The PSP sends the user back to these URLs. They are set as success, failed and error URLs in the PSP client portal.
const paymentResultPaths: Record<string, PaymentResult> = {
  '/payment/success': 'success',
  '/payment/failed': 'failed',
  '/payment/error': 'error',
}

function App() {
  const auth = useAuth()
  const [page, setPage] = useState<PageId>('zones')
  const [currentUser, setCurrentUser] = useState<CurrentUser | null>(null)
  const [errorMessage, setErrorMessage] = useState('')
  const [paymentResult, setPaymentResult] = useState<PaymentResult | null>(paymentResultPaths[window.location.pathname] ?? null)

  useEffect(() => {
    apiFetch<CurrentUser>('/me')
      .then(setCurrentUser)
      .catch((error: Error) => setErrorMessage(error.message))
  }, [])

  function changePage(nextPage: PageId) {
    if (paymentResult) {
      setPaymentResult(null)
      window.history.replaceState({}, document.title, '/')
    }
    setPage(nextPage)
  }

  return (
    <AppShell page={page} onPageChange={changePage} currentUser={currentUser} onLogout={() => auth.signoutRedirect()}>
      {errorMessage && (
        <div className="mb-4">
          <ErrorText message={errorMessage} />
        </div>
      )}
      {paymentResult && <PaymentResultPage result={paymentResult} onContinue={() => changePage('sessions')} />}
      {!paymentResult && page === 'zones' && <ZonesPage />}
      {!paymentResult && page === 'vehicles' && <VehiclesPage />}
      {!paymentResult && page === 'sessions' && <SessionsPage />}
      {!paymentResult && page === 'history' && <HistoryPage />}
    </AppShell>
  )
}

export default App
