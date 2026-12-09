import { useEffect, useState } from 'react'
import { useAuth } from 'react-oidc-context'
import { apiFetch } from './api/apiFetch'
import type { CurrentUser } from './api/types'
import { ErrorText } from './components/ui'
import { AppShell, type PageId } from './layout/AppShell'
import { HistoryPage } from './pages/HistoryPage'
import { SessionsPage } from './pages/SessionsPage'
import { VehiclesPage } from './pages/VehiclesPage'
import { ZonesPage } from './pages/ZonesPage'

function App() {
  const auth = useAuth()
  const [page, setPage] = useState<PageId>('zones')
  const [currentUser, setCurrentUser] = useState<CurrentUser | null>(null)
  const [errorMessage, setErrorMessage] = useState('')

  useEffect(() => {
    apiFetch<CurrentUser>('/me')
      .then(setCurrentUser)
      .catch((error: Error) => setErrorMessage(error.message))
  }, [])

  return (
    <AppShell page={page} onPageChange={setPage} currentUser={currentUser} onLogout={() => auth.signoutRedirect()}>
      {errorMessage && (
        <div className="mb-4">
          <ErrorText message={errorMessage} />
        </div>
      )}
      {page === 'zones' && <ZonesPage />}
      {page === 'vehicles' && <VehiclesPage />}
      {page === 'sessions' && <SessionsPage />}
      {page === 'history' && <HistoryPage />}
    </AppShell>
  )
}

export default App
