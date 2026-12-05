import { useEffect, useState } from 'react'
import { apiFetch } from '../api/apiFetch'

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
    <section className="w-full max-w-3xl space-y-3 rounded border border-slate-200 bg-white p-4">
      <h2 className="text-lg font-semibold">Payment methods</h2>
      {errorMessage && <p className="text-sm text-red-600">{errorMessage}</p>}
      <table className="w-full text-left text-sm">
        <thead className="bg-slate-100">
          <tr>
            <th className="p-2">Method</th>
            <th className="p-2">Status</th>
            <th className="p-2"></th>
          </tr>
        </thead>
        <tbody>
          {methods.map((method) => (
            <tr key={method.paymentMethodId} className="border-t border-slate-200">
              <td className="p-2">{method.displayName}</td>
              <td className="p-2">{method.active ? 'Active' : 'Inactive'}</td>
              <td className="p-2">
                <button
                  onClick={() => handleToggle(method)}
                  className="rounded border border-slate-300 px-3 py-1 text-xs hover:bg-slate-100"
                >
                  {method.active ? 'Deactivate' : 'Activate'}
                </button>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </section>
  )
}