import type { ReactNode } from 'react'

export const cardClass = 'rounded-xl border border-slate-200 bg-white shadow-sm'
export const primaryButtonClass =
  'inline-flex items-center justify-center gap-2 rounded-lg bg-blue-600 px-4 py-2 text-sm font-medium text-white shadow-sm transition hover:bg-blue-700 disabled:cursor-not-allowed disabled:opacity-50'
export const secondaryButtonClass =
  'inline-flex items-center justify-center gap-2 rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-sm font-medium text-slate-700 transition hover:bg-slate-50 disabled:opacity-50'
export const dangerButtonClass =
  'inline-flex items-center justify-center gap-2 rounded-lg border border-red-200 bg-white px-3 py-1.5 text-sm font-medium text-red-700 transition hover:bg-red-50 disabled:opacity-50'
export const inputClass =
  'w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 shadow-sm transition placeholder:text-slate-400 focus:border-blue-500 focus:ring-2 focus:ring-blue-100 focus:outline-none disabled:bg-slate-50 disabled:text-slate-500'
export const labelClass = 'flex flex-col gap-1.5 text-sm font-medium text-slate-700'

export function ErrorText({ message }: { message: string }) {
  if (!message) return null
  return <p className="rounded-lg border border-red-200 bg-red-50 px-4 py-2 text-sm text-red-700">{message}</p>
}

export function LoadingText() {
  return <p className="text-sm text-slate-500">Loading...</p>
}

export function EmptyState({ message }: { message: string }) {
  return (
    <p className="rounded-xl border border-dashed border-slate-300 bg-white px-4 py-12 text-center text-sm text-slate-500">
      {message}
    </p>
  )
}

export function PageIntro({ title, children }: { title: string; children: ReactNode }) {
  return (
    <div className="mb-6">
      <h1 className="text-2xl font-semibold text-slate-900">{title}</h1>
      <p className="mt-1 text-sm text-slate-500">{children}</p>
    </div>
  )
}

const successStatuses = new Set(['ACTIVE', 'SUCCEEDED', 'PAID', 'REFUNDED'])
const failureStatuses = new Set(['FAILED', 'CANCELLED'])

export function StatusBadge({ status }: { status: string }) {
  let tone = 'bg-slate-100 text-slate-600 ring-slate-200'
  if (successStatuses.has(status)) tone = 'bg-emerald-50 text-emerald-700 ring-emerald-200'
  if (failureStatuses.has(status)) tone = 'bg-red-50 text-red-700 ring-red-200'

  return (
    <span className={`inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset ${tone}`}>
      {status}
    </span>
  )
}

type ModalProps = {
  title: string
  description: string
  onClose: () => void
  children: ReactNode
}

export function Modal({ title, description, onClose, children }: ModalProps) {
  return (
    <div className="fixed inset-0 z-1002 overflow-y-auto bg-slate-900/30 p-4 backdrop-blur-sm">
      <div className={`mx-auto mt-16 max-w-lg p-6 shadow-xl ${cardClass}`}>
        <div className="flex items-start justify-between gap-4">
          <div>
            <h2 className="text-lg font-semibold text-slate-900">{title}</h2>
            <p className="mt-1 text-sm text-slate-500">{description}</p>
          </div>
          <button
            type="button"
            onClick={onClose}
            aria-label="Close"
            className="rounded-lg px-2 py-1 text-lg leading-none text-slate-400 hover:bg-slate-100 hover:text-slate-600"
          >
            &times;
          </button>
        </div>
        {children}
      </div>
    </div>
  )
}
