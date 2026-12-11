import { useEffect, useState } from 'react'
import { Logo } from '../components/Logo'

type PayMethod = {
  code: string
  displayName: string
}

type PayPageData = {
  merchantName: string
  amount: string
  currency: string
  status: string
  expiresAt: string
  methods: PayMethod[]
}

const statusMessages: Record<string, string> = {
  SUCCESS: 'This payment is already completed.',
  FAILED: 'This payment failed.',
  EXPIRED: 'This payment has expired.',
  REFUND_PENDING: 'This payment is being refunded.',
  REFUNDED: 'This payment was refunded.',
}

export function PayPage() {
  const transactionId = window.location.pathname.split('/')[2]
  const [data, setData] = useState<PayPageData | null>(null)
  const [errorMessage, setErrorMessage] = useState('')

  useEffect(() => {
    fetch(`/api/pay/${transactionId}`)
      .then(async (response) => {
        const body = await response.json().catch(() => null)
        if (!response.ok) {
          throw new Error(body?.error ?? `Request failed with status ${response.status}`)
        }
        setData(body)
      })
      .catch((error: Error) => setErrorMessage(error.message))
  }, [transactionId])

  async function handleSelect(method: PayMethod) {
    setErrorMessage('')
    try {
      const response = await fetch(`/api/pay/${transactionId}/select-method`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ methodCode: method.code }),
      })
      const body = await response.json().catch(() => null)
      if (!response.ok) {
        throw new Error(body?.error ?? `Request failed with status ${response.status}`)
      }
      window.location.href = body.redirectUrl
    } catch (error) {
      setErrorMessage((error as Error).message)
    }
  }

  const isPayable = data?.status === 'CREATED' || data?.status === 'PENDING'

  return (
    <main className="flex min-h-screen flex-col items-center bg-slate-50 px-4 py-12 text-slate-800">
      <Logo />
      <section className="card mt-8 w-full max-w-md overflow-hidden">
        {data && (
          <div className="border-b border-slate-200 bg-indigo-50/60 px-6 py-6 text-center">
            <p className="text-sm text-slate-500">Pay to {data.merchantName}</p>
            <p className="mt-1 text-3xl font-semibold text-slate-900">
              {data.amount} <span className="text-lg font-medium text-slate-500">{data.currency}</span>
            </p>
          </div>
        )}
        <div className="space-y-4 p-6">
          {!data && !errorMessage && <p className="text-center text-sm text-slate-500">Loading payment...</p>}
          {errorMessage && (
            <p className="rounded-lg border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700">{errorMessage}</p>
          )}
          {data && !isPayable && (
            <p className="text-center text-sm text-slate-600">{statusMessages[data.status] ?? data.status}</p>
          )}
          {data && isPayable && (
            <div className="space-y-3">
              <h2 className="text-sm font-semibold text-slate-900">Choose a payment method</h2>
              {data.methods.map((method) => (
                <button
                  key={method.code}
                  onClick={() => handleSelect(method)}
                  className="flex w-full items-center gap-3 rounded-lg border border-slate-200 px-4 py-3 text-left transition hover:border-indigo-300 hover:bg-indigo-50/50"
                >
                  <span className="flex h-9 w-9 items-center justify-center rounded-md bg-indigo-50 text-xs font-semibold text-indigo-700">
                    {method.code.slice(0, 3).toUpperCase()}
                  </span>
                  <span className="flex-1 font-medium text-slate-900">{method.displayName}</span>
                  <span className="text-slate-400">&rsaquo;</span>
                </button>
              ))}
            </div>
          )}
        </div>
      </section>
      <p className="mt-6 text-xs text-slate-400">Secure payment processed by PayHub</p>
    </main>
  )
}
