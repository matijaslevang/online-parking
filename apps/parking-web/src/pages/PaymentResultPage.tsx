import { cardClass, primaryButtonClass } from '../components/ui'

export type PaymentResult = 'success' | 'failed' | 'error'

const resultTexts: Record<PaymentResult, { title: string; message: string; icon: string; iconTone: string }> = {
  success: {
    title: 'Payment successful',
    message: 'Your parking becomes active as soon as the payment service confirms the payment. This usually takes a few seconds.',
    icon: '✓',
    iconTone: 'bg-emerald-50 text-emerald-600 ring-emerald-200',
  },
  failed: {
    title: 'Payment failed',
    message: 'The payment was declined, cancelled or expired. You were not charged and your parking was not changed.',
    icon: '✕',
    iconTone: 'bg-red-50 text-red-600 ring-red-200',
  },
  error: {
    title: 'Payment error',
    message: 'Something went wrong during the payment. Check your active parking and history before trying again.',
    icon: '!',
    iconTone: 'bg-amber-50 text-amber-600 ring-amber-200',
  },
}

type PaymentResultPageProps = {
  result: PaymentResult
  onContinue: () => void
}

export function PaymentResultPage({ result, onContinue }: PaymentResultPageProps) {
  const text = resultTexts[result]
  return (
    <section className={`mx-auto mt-8 max-w-md p-8 text-center ${cardClass}`}>
      <div className={`mx-auto flex h-14 w-14 items-center justify-center rounded-full text-2xl font-semibold ring-1 ${text.iconTone}`}>
        {text.icon}
      </div>
      <h1 className="mt-4 text-xl font-semibold text-slate-900">{text.title}</h1>
      <p className="mt-2 text-sm text-slate-500">{text.message}</p>
      <button type="button" onClick={onContinue} className={`mt-6 ${primaryButtonClass}`}>
        Go to active parking
      </button>
    </section>
  )
}
