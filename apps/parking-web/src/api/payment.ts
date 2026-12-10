import { apiFetch } from './apiFetch'
import type { ParkingOrder } from './types'

type StartPaymentResponse = {
  paymentUrl: string
}

// Creates the PSP transaction for the order and leaves the app for the PSP payment page.
export async function redirectToPayment(order: ParkingOrder) {
  const payment = await apiFetch<StartPaymentResponse>(`/orders/${order.id}/payment`, { method: 'POST' })
  window.location.assign(payment.paymentUrl)
}
