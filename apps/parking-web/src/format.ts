// API amounts are minor units with two decimal places (100 = 1.00).
export function formatMoney(amountMinor: number, currency: string): string {
  const amount = amountMinor / 100
  try {
    return new Intl.NumberFormat('sr-RS', { style: 'currency', currency }).format(amount)
  } catch {
    return `${amount.toFixed(2)} ${currency}`
  }
}

export function formatMinuteOfDay(minute: number): string {
  const clamped = Math.min(Math.max(minute, 0), 24 * 60)
  const hours = Math.floor(clamped / 60)
  const minutes = clamped % 60
  return `${String(hours).padStart(2, '0')}:${String(minutes).padStart(2, '0')}`
}

export function formatMinutes(totalMinutes: number): string {
  const hours = Math.floor(totalMinutes / 60)
  const minutes = totalMinutes % 60
  if (hours === 0) return `${minutes} min`
  if (minutes === 0) return hours === 1 ? '1 hour' : `${hours} hours`
  return `${hours} h ${minutes} min`
}

export function formatRemaining(totalSeconds: number): string {
  const seconds = Math.max(0, totalSeconds)
  const minutes = Math.floor(seconds / 60)
  const hours = Math.floor(minutes / 60)
  const rest = minutes % 60
  if (hours === 0 && rest === 0) return 'less than 1 min'
  if (hours === 0) return `${rest} min`
  if (rest === 0) return hours === 1 ? '1 hour' : `${hours} hours`
  return `${hours} h ${rest} min`
}

export function formatRateUnit(unitMinutes: number): string {
  if (unitMinutes === 60) return 'per hour'
  return `per ${unitMinutes} min`
}

export function formatExtensionPolicy(allowed: boolean, maxCount: number): string {
  if (!allowed || maxCount <= 0) return 'Not allowed'
  if (maxCount === 1) return '1 extension'
  return `${maxCount} extensions`
}

export function formatInstant(iso: string, timeZone: string): string {
  const value = new Date(iso)
  try {
    return new Intl.DateTimeFormat('sr-RS', {
      dateStyle: 'medium',
      timeStyle: 'short',
      timeZone,
    }).format(value)
  } catch {
    return new Intl.DateTimeFormat('sr-RS', {
      dateStyle: 'medium',
      timeStyle: 'short',
      timeZone: 'UTC',
    }).format(value)
  }
}

// Shows the date once when the period starts and ends on the same day, for example "11. 12. 2026. 10:00–12:00".
export function formatPeriod(startIso: string, endIso: string, timeZone: string): string {
  const options: Intl.DateTimeFormatOptions = { dateStyle: 'medium', timeStyle: 'short' }
  let formatter: Intl.DateTimeFormat
  try {
    formatter = new Intl.DateTimeFormat('sr-RS', { ...options, timeZone })
  } catch {
    formatter = new Intl.DateTimeFormat('sr-RS', { ...options, timeZone: 'UTC' })
  }
  return formatter.formatRange(new Date(startIso), new Date(endIso))
}
