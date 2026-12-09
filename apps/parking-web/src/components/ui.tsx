import type { ReactNode } from 'react'

export const primaryButtonClass =
  'rounded bg-slate-800 px-4 py-2 text-sm text-white hover:bg-slate-700 disabled:opacity-50'
export const secondaryButtonClass =
  'rounded border border-slate-300 bg-white px-3 py-1.5 text-sm text-slate-700 hover:bg-slate-50 disabled:opacity-50'
export const dangerButtonClass =
  'rounded border border-red-200 bg-white px-3 py-1.5 text-sm text-red-700 hover:bg-red-50 disabled:opacity-50'
export const inputClass = 'rounded border border-slate-300 px-2 py-1.5 text-sm'

export function ErrorText({ message }: { message: string }) {
  if (!message) return null
  return <p className="text-sm text-red-600">{message}</p>
}

export function LoadingText() {
  return <p className="text-sm text-slate-500">Loading...</p>
}

export function EmptyState({ message }: { message: string }) {
  return (
    <p className="rounded border border-dashed border-slate-300 bg-white px-4 py-10 text-center text-sm text-slate-500">
      {message}
    </p>
  )
}

export function PageIntro({ title, children }: { title: string; children: ReactNode }) {
  return (
    <div className="mb-6">
      <h2 className="text-xl font-semibold">{title}</h2>
      <p className="mt-1 text-sm text-slate-500">{children}</p>
    </div>
  )
}

const successStatuses = new Set(['ACTIVE', 'SUCCEEDED', 'PAID', 'REFUNDED'])
const failureStatuses = new Set(['FAILED', 'CANCELLED'])

export function StatusBadge({ status }: { status: string }) {
  const tone = successStatuses.has(status)
    ? 'bg-emerald-50 text-emerald-800'
    : failureStatuses.has(status)
      ? 'bg-red-50 text-red-700'
      : 'bg-slate-100 text-slate-600'

  return <span className={`rounded px-2 py-0.5 text-xs font-medium ${tone}`}>{status}</span>
}
