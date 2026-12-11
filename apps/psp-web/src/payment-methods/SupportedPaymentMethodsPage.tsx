import { useEffect, useState } from 'react'
import { apiFetch } from '../api/apiFetch'
import { PageHeader } from '../components/PageHeader'
import { StatusBadge } from '../components/StatusBadge'

type PaymentPlugin = {
  code: string
  displayName: string
}

export function SupportedPaymentMethodsPage() {
  const [plugins, setPlugins] = useState<PaymentPlugin[]>([])
  const [errorMessage, setErrorMessage] = useState('')

  useEffect(() => {
    apiFetch<PaymentPlugin[]>('/payment-plugins')
      .then(setPlugins)
      .catch((error: Error) => setErrorMessage(error.message))
  }, [])

  return (
    <section>
      <PageHeader title="Payment methods" description="Payment methods supported by the PSP, detected from the installed plugins." />
      {errorMessage && <p className="mb-4 text-sm text-red-600">{errorMessage}</p>}
      <div className="card divide-y divide-slate-100">
        {plugins.map((plugin) => (
          <div key={plugin.code} className="flex items-center justify-between gap-4 px-6 py-4">
            <div className="flex items-center gap-3">
              <div className="flex h-10 w-10 items-center justify-center rounded-lg bg-indigo-50 text-xs font-semibold text-indigo-700">
                {plugin.code.slice(0, 3).toUpperCase()}
              </div>
              <p className="font-medium text-slate-900">{plugin.displayName}</p>
            </div>
            <StatusBadge active activeText="Installed" />
          </div>
        ))}
        {plugins.length === 0 && <p className="px-6 py-10 text-center text-sm text-slate-500">No payment plugins detected.</p>}
      </div>
    </section>
  )
}
