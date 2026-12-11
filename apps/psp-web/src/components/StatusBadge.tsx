type StatusBadgeProps = {
  active: boolean
  activeText?: string
  inactiveText?: string
}

export function StatusBadge({ active, activeText = 'Active', inactiveText = 'Inactive' }: StatusBadgeProps) {
  const colorClasses = active ? 'bg-emerald-50 text-emerald-700 ring-emerald-200' : 'bg-slate-100 text-slate-600 ring-slate-200'
  const dotClass = active ? 'bg-emerald-500' : 'bg-slate-400'

  return (
    <span className={`inline-flex items-center gap-1.5 rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset ${colorClasses}`}>
      <span className={`h-1.5 w-1.5 rounded-full ${dotClass}`} />
      {active ? activeText : inactiveText}
    </span>
  )
}
