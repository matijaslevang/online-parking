import { useState } from 'react'
import { apiFetch } from '../api/apiFetch'
import type { ParkingLocation, ParkingOrder } from '../api/types'
import { formatMoney } from '../format'
import { EmptyState, PageIntro, primaryButtonClass, secondaryButtonClass, StatusBadge } from '../components/ui'

export type PendingPayment = { order: ParkingOrder; location: Pick<ParkingLocation, 'street' | 'streetFrom' | 'streetTo'> }

type PaymentsPageProps = {
  payment: PendingPayment | null
  onBrowseLocations: () => void
  onPaymentConfirmed: () => void
}

const paymentMethods = [
  { id: 'card', title: 'Card', description: 'Pay securely with a debit or credit card.' },
  { id: 'ips', title: 'QR / IPS', description: 'Open your banking app and scan a QR code.' },
  { id: 'paypal', title: 'PayPal', description: 'Continue through your PayPal account.' },
  { id: 'crypto', title: 'Cryptocurrency', description: 'Pay with a supported cryptocurrency wallet.' },
]

export function PaymentsPage({ payment, onBrowseLocations, onPaymentConfirmed }: PaymentsPageProps) {
  const [selectedMethod, setSelectedMethod] = useState('card')
  const [errorMessage, setErrorMessage] = useState('')
  const [isConfirming, setIsConfirming] = useState(false)

  if (!payment) {
    return <section><PageIntro title="Payments">Review an awaiting-payment parking order here.</PageIntro><EmptyState message="There is no parking order awaiting payment." /><button type="button" className={`mt-4 ${primaryButtonClass}`} onClick={onBrowseLocations}>Browse parking locations</button></section>
  }

  const orderID = payment.order.id
  const selected = paymentMethods.find((method) => method.id === selectedMethod) ?? paymentMethods[0]
  async function confirmDevelopmentPayment() {
    setErrorMessage('')
    setIsConfirming(true)
    try {
      await apiFetch(`/orders/${orderID}/development-confirm`, { method: 'POST' })
      onPaymentConfirmed()
    } catch (error) {
      setErrorMessage((error as Error).message)
    } finally {
      setIsConfirming(false)
    }
  }
  return <section>
    <PageIntro title="Payment">Choose a payment method for your parking order.</PageIntro>
    <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_20rem]">
      <div className="rounded border border-slate-200 bg-white p-5">
        <h3 className="font-semibold">Payment method</h3>
        <div className="mt-4 grid gap-3 sm:grid-cols-2">
          {paymentMethods.map((method) => <button key={method.id} type="button" onClick={() => setSelectedMethod(method.id)} className={`rounded border p-4 text-left ${selectedMethod === method.id ? 'border-slate-800 ring-1 ring-slate-800' : 'border-slate-200 hover:border-slate-400'}`}>
            <span className="block font-medium">{method.title}</span><span className="mt-1 block text-sm text-slate-500">{method.description}</span>
          </button>)}
        </div>
        <div className="mt-6 rounded bg-amber-50 p-4 text-sm text-amber-900">
          <p className="font-medium">{selected.title} checkout is not connected yet.</p>
          <p className="mt-1">This is a UI-only preview. No payment is sent and parking will not activate until a verified PSP result is implemented.</p>
        </div>
        <div className="mt-4 rounded border border-dashed border-amber-300 p-4 text-sm"><p className="font-medium">Development bypass</p><p className="mt-1 text-slate-600">Use this only while the PSP is unavailable. The server validates and applies this pending order as a successful test payment.</p><button type="button" disabled={isConfirming} onClick={confirmDevelopmentPayment} className={`mt-3 ${primaryButtonClass}`}>{isConfirming ? 'Activating…' : 'Simulate successful payment'}</button></div>
        {errorMessage && <p className="mt-3 text-sm text-red-600">{errorMessage}</p>}
        <div className="mt-5 flex gap-3"><button type="button" disabled className={primaryButtonClass}>Continue with {selected.title}</button><button type="button" onClick={onBrowseLocations} className={secondaryButtonClass}>Back to locations</button></div>
      </div>
      <aside className="h-fit rounded border border-slate-200 bg-white p-5">
        <h3 className="font-semibold">Order summary</h3>
        <dl className="mt-4 space-y-3 text-sm"><div><dt className="text-slate-500">Location</dt><dd>{payment.location.street}</dd><dd className="text-slate-500">{payment.location.streetFrom} – {payment.location.streetTo}</dd></div><div><dt className="text-slate-500">Amount</dt><dd className="text-lg font-semibold">{formatMoney(payment.order.amountMinor, payment.order.currency)}</dd></div><div><dt className="text-slate-500">Order status</dt><dd className="mt-1"><StatusBadge status={payment.order.status} /></dd></div></dl>
      </aside>
    </div>
  </section>
}
