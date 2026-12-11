import type { ReactNode } from 'react'
import type { CurrentUser } from '../api/types'
import { Logo } from '../components/Logo'
import { secondaryButtonClass } from '../components/ui'

export type PageId = 'zones' | 'vehicles' | 'sessions' | 'history'

const pages: { id: PageId; label: string }[] = [
  { id: 'zones', label: 'Find parking' },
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
  return (
    <div className="min-h-screen bg-slate-50 text-slate-800">
      <header className="sticky top-0 z-1001 border-b border-slate-200 bg-white/90 backdrop-blur">
        <div className="mx-auto flex w-full max-w-6xl flex-col gap-4 px-4 py-3 sm:px-6 lg:flex-row lg:items-center lg:justify-between">
          <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:gap-10">
            <button type="button" onClick={() => onPageChange('zones')} className="text-left">
              <Logo />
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
                        ? 'rounded-lg bg-blue-50 px-3 py-2 text-sm font-medium text-blue-700'
                        : 'rounded-lg px-3 py-2 text-sm font-medium text-slate-600 transition hover:bg-slate-50 hover:text-slate-900'
                    }
                  >
                    {item.label}
                  </button>
                )
              })}
            </nav>
          </div>
          <div className="flex items-center justify-between gap-3 sm:justify-end">
            {currentUser && (
              <div className="flex items-center gap-3">
                <div className="flex h-9 w-9 items-center justify-center rounded-full bg-blue-100 text-sm font-semibold text-blue-700">
                  {getInitials(currentUser.name || currentUser.username)}
                </div>
                <div className="leading-tight">
                  <p className="text-sm font-medium text-slate-900">{currentUser.name || currentUser.username}</p>
                  <p className="text-xs text-slate-500">{currentUser.email}</p>
                </div>
              </div>
            )}
            <button type="button" onClick={onLogout} className={secondaryButtonClass}>
              Log out
            </button>
          </div>
        </div>
      </header>
      <main className="mx-auto w-full max-w-6xl px-4 py-8 sm:px-6">{children}</main>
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
