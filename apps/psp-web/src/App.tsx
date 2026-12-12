import { useEffect, useState } from 'react'
import { useAuth } from 'react-oidc-context'
import { apiFetch } from './api/apiFetch'
import { AuditPage } from './audit/AuditPage'
import { ClientsPage } from './clients/ClientsPage'
import { Logo } from './components/Logo'
import { PaymentMethodsPage } from './payment-methods/PaymentMethodsPage'
import { SupportedPaymentMethodsPage } from './payment-methods/SupportedPaymentMethodsPage'
import { ClientPortalPage } from './portal/ClientPortalPage'
import { TransactionsPage } from './transactions/TransactionsPage'

type CurrentUser = {
  id: string
  username: string
  email: string
  name: string
  roles: string[]
}

type PageId = 'clients' | 'supported-payment-methods' | 'audit' | 'portal' | 'payment-methods' | 'transactions'

type NavigationItem = {
  id: PageId
  label: string
}

const superAdminNavigation: NavigationItem[] = [
  { id: 'clients', label: 'Clients' },
  { id: 'supported-payment-methods', label: 'Payment methods' },
  { id: 'audit', label: 'Audit log' },
]

const merchantNavigation: NavigationItem[] = [
  { id: 'portal', label: 'Integration' },
  { id: 'payment-methods', label: 'Payment methods' },
  { id: 'transactions', label: 'Transactions' },
]

function App() {
  const auth = useAuth()
  const [currentUser, setCurrentUser] = useState<CurrentUser | null>(null)
  const [activePage, setActivePage] = useState<PageId | null>(null)
  const [errorMessage, setErrorMessage] = useState('')

  useEffect(() => {
    apiFetch<CurrentUser>('/me')
      .then(setCurrentUser)
      .catch((error: Error) => setErrorMessage(error.message))
  }, [])

  const isSuperAdmin = currentUser?.roles.includes('super-admin') ?? false
  const isMerchant = currentUser?.roles.includes('merchant') ?? false
  const navigation = [...(isSuperAdmin ? superAdminNavigation : []), ...(isMerchant ? merchantNavigation : [])]
  const currentPage = activePage ?? navigation[0]?.id

  return (
    <div className="flex h-screen overflow-hidden bg-slate-50 text-slate-800">
      <aside className="flex w-64 shrink-0 flex-col border-r border-slate-200 bg-white">
        <div className="border-b border-slate-200 px-5 py-4">
          <Logo />
        </div>
        <nav className="flex-1 space-y-1 overflow-y-auto p-3">
          {navigation.map((item) => (
            <button
              key={item.id}
              onClick={() => setActivePage(item.id)}
              className={`w-full rounded-lg px-3 py-2 text-left text-sm font-medium transition ${
                item.id === currentPage ? 'bg-indigo-50 text-indigo-700' : 'text-slate-600 hover:bg-slate-50 hover:text-slate-900'
              }`}
            >
              {item.label}
            </button>
          ))}
        </nav>
        {currentUser && (
          <div className="border-t border-slate-200 p-4">
            <div className="flex items-center gap-3">
              <div className="flex h-9 w-9 items-center justify-center rounded-full bg-indigo-100 text-sm font-semibold text-indigo-700">
                {getInitials(currentUser.name || currentUser.username)}
              </div>
              <div className="min-w-0 flex-1">
                <p className="truncate text-sm font-medium text-slate-900">{currentUser.name || currentUser.username}</p>
                <p className="truncate text-xs text-slate-500">{currentUser.username}</p>
              </div>
            </div>
            <button className="btn-secondary mt-3 w-full" onClick={() => auth.signoutRedirect()}>
              Log out
            </button>
          </div>
        )}
      </aside>

      <main className="flex-1 overflow-y-auto">
        <div className="mx-auto max-w-6xl px-8 py-8">
          {errorMessage && <p className="mb-4 text-sm text-red-600">{errorMessage}</p>}
          {currentPage === 'clients' && <ClientsPage />}
          {currentPage === 'supported-payment-methods' && <SupportedPaymentMethodsPage />}
          {currentPage === 'audit' && <AuditPage />}
          {currentPage === 'portal' && <ClientPortalPage />}
          {currentPage === 'payment-methods' && <PaymentMethodsPage />}
          {currentPage === 'transactions' && <TransactionsPage />}
        </div>
      </main>
    </div>
  )
}

function getInitials(name: string): string {
  return name
    .split(' ')
    .map((part) => part[0])
    .join('')
    .slice(0, 2)
    .toUpperCase()
}

export default App