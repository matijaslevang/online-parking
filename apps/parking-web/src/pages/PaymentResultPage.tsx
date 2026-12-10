import { primaryButtonClass } from '../components/ui'

export type PaymentResult = 'success' | 'failed' | 'error'

const resultTexts: Record<PaymentResult, { title: string; message: string; tone: string }> = {
  success: {
    title: 'Payment successful',
    message: 'Your parking becomes active as soon as the payment service confirms the payment. This usually takes a few seconds.',
    tone: 'border-emerald-200 bg-emerald-50 text-emerald-900',
  },
  failed: {
    title: 'Payment failed',
    message: 'The payment was declined, cancelled or expired. You were not charged and your parking was not changed.',
    tone: 'border-red-200 bg-red-50 text-red-900',
  },
  error: {
    title: 'Payment error',
    message: 'Something went wrong during the payment. Check your active parking and history before trying again.',
    tone: 'border-amber-200 bg-amber-50 text-amber-900',
  },
}

type PaymentResultPageProps = {
  result: PaymentResult
  onContinue: () => void
}

export function PaymentResultPage({ result, onContinue }: PaymentResultPageProps) {
  const text = resultTexts[result]
  return (
    <section className={`mx-auto max-w-lg rounded border p-6 ${text.tone}`}>
      <h2 className="text-xl font-semibold">{text.title}</h2>
      <p className="mt-2 text-sm">{text.message}</p>
      <button type="button" onClick={onContinue} className={`mt-5 ${primaryButtonClass}`}>
        Go to active parking
      </button>
    </section>
  )
}
