export function Logo() {
  return (
    <div className="flex items-center gap-2.5">
      <svg width="32" height="32" viewBox="0 0 32 32" aria-hidden="true">
        <rect width="32" height="32" rx="9" fill="#2563EB" />
        <path d="M11 24V8h6.5a5 5 0 0 1 0 10H15v6z M15 11.5v3h2.3a1.5 1.5 0 0 0 0-3z" fill="#fff" fillRule="evenodd" />
      </svg>
      <div className="leading-tight">
        <p className="text-sm font-semibold text-slate-900">ParkNS</p>
        <p className="text-xs text-slate-500">Online parking · Novi Sad</p>
      </div>
    </div>
  )
}
