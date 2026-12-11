type LogoProps = {
  showName?: boolean
}

export function Logo({ showName = true }: LogoProps) {
  return (
    <div className="flex items-center gap-2.5">
      <svg width="32" height="32" viewBox="0 0 32 32" aria-hidden="true">
        <rect width="32" height="32" rx="9" fill="#4F46E5" />
        <rect x="8" y="10" width="16" height="4" rx="2" fill="#fff" />
        <rect x="8" y="18" width="10" height="4" rx="2" fill="#C7D2FE" />
      </svg>
      {showName && (
        <div className="leading-tight">
          <p className="text-sm font-semibold text-slate-900">PayHub</p>
          <p className="text-xs text-slate-500">Payment Service Provider</p>
        </div>
      )}
    </div>
  )
}
