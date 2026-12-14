// Checks in the browser give the customer immediate feedback. The bank checks everything again.

export type CardBrand = 'VISA' | 'MASTERCARD' | 'DINACARD'

export const acceptedBrands: CardBrand[] = ['VISA', 'MASTERCARD', 'DINACARD']

export type CardForm = {
  pan: string
  expiryDate: string
  securityCode: string
  cardHolderName: string
}

export type CardFormErrors = Partial<Record<keyof CardForm, string>>

export function digitsOnly(value: string): string {
  return value.replace(/\D/g, '')
}

// Luhn: from the right, every second digit is doubled (minus 9 if it is above 9), and the sum must be divisible by 10.
export function passesLuhn(digits: string): boolean {
  let sum = 0
  let double = false
  for (let index = digits.length - 1; index >= 0; index--) {
    let digit = Number(digits[index])
    if (double) {
      digit = digit * 2
      if (digit > 9) {
        digit = digit - 9
      }
    }
    sum += digit
    double = !double
  }
  return sum % 10 === 0
}

export function detectBrand(digits: string): CardBrand | null {
  if (digits.startsWith('9891')) {
    return 'DINACARD'
  }
  if (digits.startsWith('4')) {
    return 'VISA'
  }
  const firstTwo = Number(digits.slice(0, 2))
  const firstFour = Number(digits.slice(0, 4))
  if (digits.length >= 4 && ((firstTwo >= 51 && firstTwo <= 55) || (firstFour >= 2221 && firstFour <= 2720))) {
    return 'MASTERCARD'
  }
  return null
}

// "4111111111111111" -> "4111 1111 1111 1111"
export function formatPAN(value: string): string {
  return digitsOnly(value).slice(0, 19).replace(/(\d{4})(?=\d)/g, '$1 ')
}

// "1229" -> "12/29"
export function formatExpiryDate(value: string): string {
  const digits = digitsOnly(value).slice(0, 4)
  if (digits.length <= 2) {
    return digits
  }
  return digits.slice(0, 2) + '/' + digits.slice(2)
}

export function validateCardForm(form: CardForm, now: Date = new Date()): CardFormErrors {
  const errors: CardFormErrors = {}

  const pan = digitsOnly(form.pan)
  if (pan.length < 13 || pan.length > 19 || !passesLuhn(pan)) {
    errors.pan = 'Card number is not valid.'
  } else if (detectBrand(pan) === null) {
    errors.pan = 'This card type is not accepted.'
  }

  const expiryMatch = /^(\d{2})\/(\d{2})$/.exec(form.expiryDate)
  const month = expiryMatch ? Number(expiryMatch[1]) : 0
  if (!expiryMatch || month < 1 || month > 12) {
    errors.expiryDate = 'Expiry date must be in MM/YY format.'
  } else {
    // The card is valid until the end of its expiry month.
    const firstDayAfterExpiry = Date.UTC(2000 + Number(expiryMatch[2]), month, 1)
    if (now.getTime() >= firstDayAfterExpiry) {
      errors.expiryDate = 'This card has expired.'
    }
  }

  if (!/^\d{3}$/.test(form.securityCode)) {
    errors.securityCode = 'Security code must have 3 digits.'
  }

  const holderName = form.cardHolderName.trim().replace(/\s+/g, ' ')
  if (holderName.length < 2 || holderName.length > 26 || !/^[\p{L} '.-]+$/u.test(holderName)) {
    errors.cardHolderName = 'Enter the name as printed on the card.'
  }

  return errors
}
