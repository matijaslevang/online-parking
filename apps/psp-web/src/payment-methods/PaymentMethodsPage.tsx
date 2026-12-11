import { useEffect, useState } from 'react'
import { apiFetch } from '../api/apiFetch'
import { PageHeader } from '../components/PageHeader'
import { StatusBadge } from '../components/StatusBadge'

type PaymentMethod = {
  paymentMethodId: number
  code: string
  displayName: string
  active: boolean
}

export function PaymentMethodsPage() {
  const [methods, setMethods] = useState<PaymentMethod[]>([])
  const [errorMessage, setErrorMessage] = useState('')

  useEffect(() => {
    apiFetch<PaymentMethod[]>('/my/payment-methods')
      .then(setMethods)
      .catch((error: Error) => setErrorMessage(error.message))
  }, [])

  async function handleToggle(method: PaymentMethod) {
    setErrorMessage('')
    try {
      await apiFetch(`/my/payment-methods/${method.paymentMethodId}/active`, {
        method: 'PATCH',
        body: { active: !method.active },
      })
      setMethods(methods.map((item) => (item.paymentMethodId === method.paymentMethodId ? { ...item, active: !method.active } : item)))
    } catch (error) {
      setErrorMessage((error as Error).message)
    }
  }

  return (
    <section>
      <PageHeader title="Payment methods" description="Choose which payment methods your customers can use at checkout." />
      {errorMessage && <p className="mb-4 text-sm text-red-600">{errorMessage}</p>}
      <div className="card divide-y divide-slate-100">
        {methods.map((method) => (
          <div key={method.paymentMethodId} className="flex items-center justify-between gap-4 px-6 py-4">
            <div className="flex items-center gap-3">
              <div className="flex h-10 w-10 items-center justify-center rounded-lg bg-indigo-50 text-xs font-semibold text-indigo-700">
                {method.code.slice(0, 3).toUpperCase()}
              </div>
              <p className="font-medium text-slate-900">{method.displayName}</p>
            </div>
            <div className="flex items-center gap-4">
              <StatusBadge active={method.active} />
              <button onClick={() => handleToggle(method)} className="btn-secondary">
                {method.active ? 'Deactivate' : 'Activate'}
              </button>
            </div>
          </div>
        ))}
        {methods.length === 0 && <p className="px-6 py-10 text-center text-sm text-slate-500">No payment methods available.</p>}
      </div>
    </section>
  )
}
