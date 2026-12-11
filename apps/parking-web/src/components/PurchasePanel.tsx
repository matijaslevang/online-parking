import { useEffect, useState, type FormEvent } from 'react'
import { apiFetch } from '../api/apiFetch'
import { redirectToPayment } from '../api/payment'
import type { ParkingLocation, ParkingOrder, Vehicle } from '../api/types'
import { formatMoney } from '../format'
import { ErrorText, Modal, inputClass, labelClass, primaryButtonClass, secondaryButtonClass } from './ui'

export function PurchasePanel({ location, onClose }: { location: ParkingLocation; onClose: () => void }) {
  const [vehicles, setVehicles] = useState<Vehicle[]>([])
  const [vehicleID, setVehicleID] = useState('')
  const [duration, setDuration] = useState(String(location.minDurationMinutes))
  const [errorMessage, setErrorMessage] = useState('')
  const [isSubmitting, setIsSubmitting] = useState(false)
  const [createdOrder, setCreatedOrder] = useState<ParkingOrder | null>(null)

  useEffect(() => {
    apiFetch<Vehicle[]>('/vehicles')
      .then(setVehicles)
      .catch((error: Error) => setErrorMessage(error.message))
  }, [])

  async function submit(event: FormEvent) {
    event.preventDefault()
    setErrorMessage('')
    setIsSubmitting(true)
    try {
      // After a failed payment start, the retry reuses the order that was already created.
      let order = createdOrder
      if (!order) {
        order = await apiFetch<ParkingOrder>('/orders', {
          method: 'POST',
          body: {
            parkingLocationId: location.id,
            vehicleId: Number(vehicleID),
            durationMinutes: Number(duration),
            idempotencyKey: crypto.randomUUID(),
          },
        })
        setCreatedOrder(order)
      }
      await redirectToPayment(order)
    } catch (error) {
      setErrorMessage((error as Error).message)
      setIsSubmitting(false)
    }
  }

  return (
    <Modal
      title="Buy parking"
      description={`${location.name}. The total is calculated by the server.`}
      onClose={onClose}
    >
      {createdOrder && (
        <p className="mt-5 rounded-lg bg-blue-50 p-4 text-sm font-medium text-blue-900">
          Total: {formatMoney(createdOrder.amountMinor, createdOrder.currency)}
        </p>
      )}
      <form onSubmit={submit} className="mt-5 space-y-4">
        <label className={labelClass}>
          Vehicle
          <select
            required
            disabled={createdOrder !== null}
            value={vehicleID}
            onChange={(event) => setVehicleID(event.target.value)}
            className={inputClass}
          >
            <option value="">Select a vehicle</option>
            {vehicles.map((vehicle) => (
              <option key={vehicle.id} value={vehicle.id}>
                {vehicle.licencePlate}
                {vehicle.label ? ` — ${vehicle.label}` : ''}
              </option>
            ))}
          </select>
        </label>
        {vehicles.length === 0 && <p className="text-sm text-amber-700">Add a vehicle before buying parking.</p>}
        <label className={labelClass}>
          Duration (minutes)
          <input
            required
            disabled={createdOrder !== null}
            type="number"
            min={location.minDurationMinutes}
            max={location.maxDurationMinutes}
            value={duration}
            onChange={(event) => setDuration(event.target.value)}
            className={inputClass}
          />
        </label>
        <ErrorText message={errorMessage} />
        <div className="flex gap-2">
          <button type="submit" disabled={isSubmitting || !vehicleID} className={primaryButtonClass}>
            {isSubmitting ? 'Redirecting to payment…' : 'Continue to payment'}
          </button>
          <button type="button" onClick={onClose} className={secondaryButtonClass}>
            Cancel
          </button>
        </div>
      </form>
    </Modal>
  )
}
