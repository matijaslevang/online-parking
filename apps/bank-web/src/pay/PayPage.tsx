import { QRCodeSVG } from 'qrcode.react'
import { useEffect, useState } from 'react'
import { CardPaymentForm } from './CardPaymentForm'

type QRCodeData = {
  payload: string
  amountRsd: string
  exchangeRate: number
}

type PaymentPageData = {
  merchantName: string
  amount: string
  currency: string
  method: 'CARD' | 'QR'
  status: 'CREATED' | 'SUCCESS' | 'FAILED' | 'EXPIRED'
  expiresAt: string
  returnUrl: string
  qrCode?: QRCodeData
}

// The page asks the bank for the status this often, so it notices when the QR code was paid in the mobile app.
const refreshIntervalMs = 3000
const redirectDelayMs = 3000

const finalStatusMessages: Record<string, string> = {
  SUCCESS: 'Payment successful.',
  FAILED: 'Payment failed.',
  EXPIRED: 'Payment time has expired.',
}

export function PayPage() {
  const paymentId = window.location.pathname.split('/')[2]
  const [data, setData] = useState<PaymentPageData | null>(null)
  const [errorMessage, setErrorMessage] = useState('')
  const [now, setNow] = useState(() => Date.now())

  useEffect(() => {
    let stopped = false

    async function load() {
      try {
        const response = await fetch(`/api/payments/${paymentId}`)
        const body = await response.json().catch(() => null)
        if (!response.ok) {
          throw new Error(body?.error ?? `Request failed with status ${response.status}`)
        }
        if (!stopped) setData(body)
      } catch (error) {
        if (!stopped) setErrorMessage((error as Error).message)
      }
    }

    load()
    const timer = window.setInterval(() => {
      load()
      setNow(Date.now())
    }, refreshIntervalMs)
    return () => {
      stopped = true
      window.clearInterval(timer)
    }
  }, [paymentId])

  const isFinal = data !== null && data.status !== 'CREATED'

  // After the final status the customer goes back to the PSP, which sends them on to the merchant.
  useEffect(() => {
    if (!isFinal || !data) return
    const timer = window.setTimeout(() => window.location.assign(data.returnUrl), redirectDelayMs)
    return () => window.clearTimeout(timer)
  }, [isFinal, data])

  const remainingSeconds = data ? Math.max(0, Math.floor((new Date(data.expiresAt).getTime() - now) / 1000)) : 0

  return (
    <main className="flex min-h-screen flex-col items-center gap-6 bg-slate-50 p-8 text-slate-800">
      <h1 className="text-2xl font-semibold">Bank payment</h1>
      {errorMessage && <p className="text-sm text-red-600">{errorMessage}</p>}
      {data && (
        <section className="w-full max-w-md space-y-4 rounded border border-slate-200 bg-white p-6">
          <div>
            <p className="text-sm text-slate-500">{data.merchantName}</p>
            <p className="text-2xl font-semibold">
              {data.amount} {data.currency}
            </p>
          </div>

          {isFinal && (
            <div className="space-y-3">
              <p className="text-sm">{finalStatusMessages[data.status]} Returning to the merchant...</p>
              <a href={data.returnUrl} className="text-sm text-slate-600 underline">
                Return now
              </a>
            </div>
          )}

          {!isFinal && data.method === 'QR' && data.qrCode && (
            <div className="space-y-3">
              <p className="text-sm">Scan the code with your bank's mobile app and confirm the payment.</p>
              <div className="flex justify-center rounded border border-slate-200 p-4">
                <QRCodeSVG value={data.qrCode.payload} size={240} level="M" />
              </div>
              <p className="text-sm">
                Amount to pay: <span className="font-semibold">{data.qrCode.amountRsd} RSD</span>
                {data.currency !== 'RSD' && (
                  <span className="text-slate-500"> (1 {data.currency} = {data.qrCode.exchangeRate.toFixed(4)} RSD)</span>
                )}
              </p>
              <p className="text-xs text-slate-500">
                Time left: {Math.floor(remainingSeconds / 60)}:{String(remainingSeconds % 60).padStart(2, '0')}
              </p>
            </div>
          )}

          {!isFinal && data.method === 'CARD' && (
            <CardPaymentForm
              paymentId={paymentId}
              amount={data.amount}
              currency={data.currency}
              remainingSeconds={remainingSeconds}
              onFinished={(status) => setData({ ...data, status })}
            />
          )}
        </section>
      )}
    </main>
  )
}
