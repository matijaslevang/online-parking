import { useEffect, useState } from 'react'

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
    <main className="flex min-h-screen flex-col items-center gap-6 bg-slate-50 p-8 text-slate-800">
      <h1 className="text-2xl font-semibold">Payment</h1>
      {errorMessage && <p className="text-sm text-red-600">{errorMessage}</p>}
      {data && (
        <section className="w-full max-w-md space-y-4 rounded border border-slate-200 bg-white p-4">
          <div>
            <p className="text-sm text-slate-500">{data.merchantName}</p>
            <p className="text-2xl font-semibold">
              {data.amount} {data.currency}
            </p>
          </div>
          {!isPayable && <p className="text-sm">{statusMessages[data.status] ?? data.status}</p>}
          {isPayable && (
            <div className="space-y-2">
              <h2 className="text-sm font-semibold">Choose a payment method</h2>
              {data.methods.map((method) => (
                <button
                  key={method.code}
                  onClick={() => handleSelect(method)}
                  className="w-full rounded border border-slate-300 px-4 py-3 text-left hover:bg-slate-100"
                >
                  {method.displayName}
                </button>
              ))}
            </div>
          )}
        </section>
      )}
    </main>
  )
}