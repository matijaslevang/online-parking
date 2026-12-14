import { useState, type FormEvent, type ReactNode } from 'react'
import {
  acceptedBrands,
  detectBrand,
  digitsOnly,
  formatExpiryDate,
  formatPAN,
  validateCardForm,
  type CardBrand,
  type CardForm,
  type CardFormErrors,
} from './cardValidation'

type CardPaymentFormProps = {
  paymentId: string
  amount: string
  currency: string
  remainingSeconds: number
  onFinished: (status: 'SUCCESS' | 'FAILED') => void
}

const brandNames: Record<CardBrand, string> = {
  VISA: 'Visa',
  MASTERCARD: 'Mastercard',
  DINACARD: 'DinaCard',
}

const emptyForm: CardForm = { pan: '', expiryDate: '', securityCode: '', cardHolderName: '' }

export function CardPaymentForm({ paymentId, amount, currency, remainingSeconds, onFinished }: CardPaymentFormProps) {
  const [form, setForm] = useState<CardForm>(emptyForm)
  const [errors, setErrors] = useState<CardFormErrors>({})
  const [submitted, setSubmitted] = useState(false)
  const [sending, setSending] = useState(false)
  const [errorMessage, setErrorMessage] = useState('')

  const detectedBrand = detectBrand(digitsOnly(form.pan))
  const timeIsUp = remainingSeconds <= 0

  function updateField(field: keyof CardForm, value: string) {
    const nextForm = { ...form, [field]: value }
    setForm(nextForm)
    if (submitted) {
      setErrors(validateCardForm(nextForm))
    }
  }

  async function handleSubmit(event: FormEvent) {
    event.preventDefault()
    if (sending || timeIsUp) return

    setSubmitted(true)
    const formErrors = validateCardForm(form)
    setErrors(formErrors)
    if (Object.keys(formErrors).length > 0) return

    setSending(true)
    setErrorMessage('')
    try {
      const response = await fetch(`/api/payments/${paymentId}/card`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        cache: 'no-store',
        body: JSON.stringify({ ...form, pan: digitsOnly(form.pan) }),
      })
      const body = await response.json().catch(() => null)
      if (response.ok) {
        onFinished(body.status)
        return
      }
      if (response.status === 400 && body?.fields) {
        setErrors(body.fields)
      } else {
        setErrorMessage(body?.error ?? 'The payment could not be processed. Try again.')
      }
    } catch {
      setErrorMessage('Connection to the bank failed. Try again.')
    }
    setSending(false)
  }

  return (
    <form onSubmit={handleSubmit} noValidate className="space-y-4">
      <div className="flex flex-wrap gap-2" aria-label="Accepted cards">
        {acceptedBrands.map((brand) => (
          <span
            key={brand}
            className={
              'rounded border px-2 py-1 text-xs font-semibold ' +
              (brand === detectedBrand ? 'border-slate-800 bg-slate-800 text-white' : 'border-slate-300 text-slate-600') +
              (detectedBrand !== null && brand !== detectedBrand ? ' opacity-40' : '')
            }
          >
            {brandNames[brand]}
          </span>
        ))}
      </div>

      <Field label="Card number" error={errors.pan}>
        <input
          className={inputClass(errors.pan)}
          inputMode="numeric"
          autoComplete="cc-number"
          placeholder="0000 0000 0000 0000"
          value={form.pan}
          onChange={(event) => updateField('pan', formatPAN(event.target.value))}
        />
      </Field>

      <div className="grid grid-cols-2 gap-4">
        <Field label="Expiry date" error={errors.expiryDate}>
          <input
            className={inputClass(errors.expiryDate)}
            inputMode="numeric"
            autoComplete="cc-exp"
            placeholder="MM/YY"
            value={form.expiryDate}
            onChange={(event) => updateField('expiryDate', formatExpiryDate(event.target.value))}
          />
        </Field>
        <Field label="Security code" error={errors.securityCode}>
          <input
            className={inputClass(errors.securityCode)}
            type="password"
            inputMode="numeric"
            autoComplete="cc-csc"
            placeholder="CVV"
            value={form.securityCode}
            onChange={(event) => updateField('securityCode', digitsOnly(event.target.value).slice(0, 3))}
          />
        </Field>
      </div>

      <Field label="Card holder name" error={errors.cardHolderName}>
        <input
          className={inputClass(errors.cardHolderName)}
          autoComplete="cc-name"
          placeholder="As printed on the card"
          maxLength={26}
          value={form.cardHolderName}
          onChange={(event) => updateField('cardHolderName', event.target.value)}
        />
      </Field>

      {errorMessage && <p className="text-sm text-red-600">{errorMessage}</p>}

      <button
        type="submit"
        disabled={sending || timeIsUp}
        className="w-full rounded bg-slate-800 px-4 py-2 font-medium text-white hover:bg-slate-700 disabled:opacity-50"
      >
        {sending ? 'Processing...' : `Pay ${amount} ${currency}`}
      </button>
      <p className="text-xs text-slate-500">
        Time left: {Math.floor(remainingSeconds / 60)}:{String(remainingSeconds % 60).padStart(2, '0')}. The form can be
        submitted only once.
      </p>
    </form>
  )
}

function inputClass(error: string | undefined): string {
  return 'w-full rounded border px-3 py-2 ' + (error ? 'border-red-500' : 'border-slate-300')
}

function Field({ label, error, children }: { label: string; error?: string; children: ReactNode }) {
  return (
    <label className="block space-y-1">
      <span className="text-sm font-medium">{label}</span>
      {children}
      {error && <span className="block text-xs text-red-600">{error}</span>}
    </label>
  )
}
