import type { ReactNode } from 'react'

type SecretNoticeProps = {
  title: string
  children: ReactNode
}

export function SecretNotice({ title, children }: SecretNoticeProps) {
  return (
    <div className="rounded-lg border border-amber-200 bg-amber-50 p-4 text-sm text-amber-900">
      <p className="font-semibold">{title}</p>
      <div className="mt-2 space-y-2">{children}</div>
    </div>
  )
}

export function SecretValue({ label, value }: { label: string; value: string }) {
  return (
    <div>
      <p className="text-xs font-medium tracking-wide text-amber-800 uppercase">{label}</p>
      <p className="mt-0.5 rounded-md bg-white/70 px-2 py-1 font-mono text-sm break-all text-slate-900">{value}</p>
    </div>
  )
}
