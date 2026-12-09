import type { ReactNode } from 'react'
import type { CurrentUser } from '../api/types'

export type PageId = 'zones' | 'payments' | 'vehicles' | 'sessions' | 'history'

const pages: { id: PageId; label: string }[] = [
  { id: 'zones', label: 'Parking locations' },
  { id: 'payments', label: 'Payments' },
  { id: 'vehicles', label: 'Vehicles' },
  { id: 'sessions', label: 'Active parking' },
  { id: 'history', label: 'History' },
]

type AppShellProps = {
  page: PageId
  onPageChange: (page: PageId) => void
  currentUser: CurrentUser | null
  onLogout: () => void
  children: ReactNode
}

export function AppShell({ page, onPageChange, currentUser, onLogout, children }: AppShellProps) {
  const visibleRoles = currentUser?.roles.filter((role) => !role.startsWith('default-roles')) ?? []

  return (
    <div className="min-h-screen bg-slate-50 text-slate-800">
      <header className="sticky top-0 z-10 border-b border-slate-200 bg-white">
        <div className="mx-auto flex w-full max-w-6xl flex-col gap-4 px-4 py-4 sm:px-6 lg:flex-row lg:items-center lg:justify-between">
          <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:gap-8">
            <button type="button" onClick={() => onPageChange('zones')} className="text-left text-lg font-semibold">
              Online Parking
            </button>
            <nav className="flex flex-wrap gap-1">
              {pages.map((item) => {
                const selected = item.id === page
                return (
                  <button
                    key={item.id}
                    type="button"
                    aria-current={selected ? 'page' : undefined}
                    onClick={() => onPageChange(item.id)}
                    className={
                      selected
                        ? 'rounded bg-slate-800 px-3 py-1.5 text-sm font-medium text-white'
                        : 'rounded px-3 py-1.5 text-sm font-medium text-slate-600 hover:bg-slate-100'
                    }
                  >
                    {item.label}
                  </button>
                )
              })}
            </nav>
          </div>
          <div className="flex items-center justify-between gap-4 text-sm sm:justify-end">
            {currentUser && (
              <div className="text-right">
                <p>
                  {currentUser.name} <span className="text-slate-500">({currentUser.username})</span>
                </p>
                {visibleRoles.length > 0 && <p className="text-xs text-slate-400">{visibleRoles.join(', ')}</p>}
              </div>
            )}
            <button
              type="button"
              onClick={onLogout}
              className="rounded bg-slate-800 px-4 py-2 text-sm text-white hover:bg-slate-700"
            >
              Log out
            </button>
          </div>
        </div>
      </header>
      <main className="mx-auto w-full max-w-6xl px-4 py-8 sm:px-6">{children}</main>
    </div>
  )
}
