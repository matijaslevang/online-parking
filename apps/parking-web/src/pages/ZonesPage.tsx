import { useEffect, useState, type FormEvent } from 'react'
import { apiFetch } from '../api/apiFetch'
import { redirectToPayment } from '../api/payment'
import type { MapSegment, ParkingLocation, ParkingOrder, Vehicle } from '../api/types'
import { NoviSadZoneMap } from '../components/NoviSadZoneMap'
import { EmptyState, ErrorText, LoadingText, PageIntro, inputClass, primaryButtonClass } from '../components/ui'
import { formatExtensionPolicy, formatMinuteOfDay, formatMinutes, formatMoney, formatRateUnit } from '../format'
export function ZonesPage() {
  const [locations, setLocations] = useState<ParkingLocation[]>([])
  const [errorMessage, setErrorMessage] = useState('')
  const [isLoading, setIsLoading] = useState(true)
  const [purchaseLocation, setPurchaseLocation] = useState<ParkingLocation | null>(null)
  const [selectedLocationID, setSelectedLocationID] = useState<number | null>(null)
  const [mapSegment, setMapSegment] = useState<MapSegment | null>(null)
  const [mapErrorMessage, setMapErrorMessage] = useState('')
  const [isLocating, setIsLocating] = useState(false)

  useEffect(() => {
    apiFetch<ParkingLocation[]>('/parking-locations')
      .then(setLocations)
      .catch((error: Error) => setErrorMessage(error.message))
      .finally(() => setIsLoading(false))
  }, [])

  function selectLocation(locationID: number) {
    setSelectedLocationID(locationID)
    setIsLocating(true)
    setMapErrorMessage('')
    setMapSegment(null)
    apiFetch<MapSegment>(`/parking-locations/${locationID}/map-segment`)
      .then(setMapSegment)
      .catch((error: Error) => setMapErrorMessage(error.message))
      .finally(() => setIsLocating(false))
  }

  return (
    <section>
      <PageIntro title="Parking locations">Choose a street range and review its price list, charging hours, duration limits and extension rules.</PageIntro>
      {isLoading && <LoadingText />}
      <ErrorText message={errorMessage} />
      {!isLoading && locations.length === 0 && !errorMessage && <EmptyState message="No parking locations are available." />}
      <NoviSadZoneMap locations={locations} selectedLocationID={selectedLocationID} mapSegment={mapSegment} />
      {selectedLocationID && <p className="my-3 text-sm text-slate-600">{isLocating ? 'Locating the selected street range on OpenStreetMap…' : 'The selected parking street range is highlighted on the map in its zone color.'}</p>}
      <ErrorText message={mapErrorMessage} />
      <div className="mt-6 grid gap-4 lg:grid-cols-2">
        {locations.map((location) => (
          <article key={location.id} className={`rounded border bg-white p-5 ${selectedLocationID === location.id ? 'border-slate-500 ring-2 ring-slate-200' : 'border-slate-200'}`}>
            <div className="flex items-start justify-between gap-3">
              <div>
                <h3 className="text-lg font-semibold">{location.street}</h3>
                <p className="text-sm text-slate-500">{location.streetFrom} – {location.streetTo}</p>
              </div>
              <span className="rounded px-2 py-1 text-xs font-semibold text-white" style={{ backgroundColor: zoneColor(location.zoneType) }}>{location.zoneType}</span>
            </div>
            <p className="mt-3 text-sm text-slate-600">{location.description}</p>
            <dl className="mt-4 grid grid-cols-2 gap-3 text-sm">
              <div>
                <dt className="text-slate-500">Per purchase</dt>
                <dd>
                  {formatMinutes(location.minDurationMinutes)} – {formatMinutes(location.maxDurationMinutes)}
                </dd>
              </div>
              <div>
                <dt className="text-slate-500">Total limit</dt>
                <dd>{formatMinutes(location.maxTotalDurationMinutes)}</dd>
              </div>
              <div>
                <dt className="text-slate-500">Charging hours</dt>
                <dd>
                  {formatMinuteOfDay(location.chargingStartMinute)}–{formatMinuteOfDay(location.chargingEndMinute)}
                </dd>
              </div>
              <div>
                <dt className="text-slate-500">Extension</dt>
                <dd>{formatExtensionPolicy(location.extensionAllowed, location.maxExtensionCount)}</dd>
              </div>
            </dl>
            <table className="mt-4 w-full text-left text-sm">
              <thead>
                <tr className="text-slate-500">
                  <th className="pb-1 font-medium">Time</th>
                  <th className="pb-1 font-medium">Price</th>
                </tr>
              </thead>
              <tbody>
                {location.rateBands.map((band) => (
                  <tr key={`${band.startMinute}-${band.endMinute}`} className="border-t border-slate-100">
                    <td className="py-1.5">
                      {formatMinuteOfDay(band.startMinute)}–{formatMinuteOfDay(band.endMinute)}
                    </td>
                    <td className="py-1.5">
                      {formatMoney(band.amountMinor, band.currency)} {formatRateUnit(band.unitMinutes)}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
            <div className="mt-4 flex gap-2">
            <button type="button" onClick={() => selectLocation(location.id)} className="rounded bg-slate-200 px-4 py-2 text-sm font-medium text-slate-800 hover:bg-slate-300">
              Show on map
            </button>
            <button type="button" onClick={() => { selectLocation(location.id); setPurchaseLocation(location) }} className={primaryButtonClass}>
              Buy parking
            </button>
            </div>
          </article>
        ))}
      </div>
      {purchaseLocation && <PurchasePanel location={purchaseLocation} onClose={() => setPurchaseLocation(null)} />}
    </section>
  )
}

function PurchasePanel({ location, onClose }: { location: ParkingLocation; onClose: () => void }) {
  const [vehicles, setVehicles] = useState<Vehicle[]>([])
  const [vehicleID, setVehicleID] = useState('')
  const [duration, setDuration] = useState(String(location.minDurationMinutes))
  const [errorMessage, setErrorMessage] = useState('')
  const [isSubmitting, setIsSubmitting] = useState(false)
  const [createdOrder, setCreatedOrder] = useState<ParkingOrder | null>(null)

  useEffect(() => { apiFetch<Vehicle[]>('/vehicles').then(setVehicles).catch((error: Error) => setErrorMessage(error.message)) }, [])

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
          body: { parkingLocationId: location.id, vehicleId: Number(vehicleID), durationMinutes: Number(duration), idempotencyKey: crypto.randomUUID() },
        })
        setCreatedOrder(order)
      }
      await redirectToPayment(order)
    } catch (error) {
      setErrorMessage((error as Error).message)
      setIsSubmitting(false)
    }
  }

  return <div className="fixed inset-0 z-1000 overflow-y-auto bg-slate-950/40 p-4"><div className="mx-auto mt-10 max-w-lg rounded bg-white p-6 shadow-xl">
    <div className="flex items-start justify-between gap-4"><div><h3 className="text-lg font-semibold">Buy parking — {location.street}</h3><p className="text-sm text-slate-500">{location.streetFrom} – {location.streetTo}. The server validates the duration and calculates the total.</p></div><button type="button" onClick={onClose} className="text-slate-500">Close</button></div>
    {createdOrder && (
      <p className="mt-5 rounded bg-slate-100 p-4 text-sm text-slate-700">
        Total: {formatMoney(createdOrder.amountMinor, createdOrder.currency)}
      </p>
    )}
    <form onSubmit={submit} className="mt-5 space-y-4">
      <label className="flex flex-col gap-1 text-sm">Vehicle<select required disabled={createdOrder !== null} value={vehicleID} onChange={(event) => setVehicleID(event.target.value)} className={inputClass}><option value="">Select a vehicle</option>{vehicles.map((vehicle) => <option key={vehicle.id} value={vehicle.id}>{vehicle.licencePlate}{vehicle.label ? ` — ${vehicle.label}` : ''}</option>)}</select></label>
      {vehicles.length === 0 && <p className="text-sm text-amber-700">Add a vehicle before buying parking.</p>}
      <label className="flex flex-col gap-1 text-sm">Duration (minutes)<input required disabled={createdOrder !== null} type="number" min={location.minDurationMinutes} max={location.maxDurationMinutes} value={duration} onChange={(event) => setDuration(event.target.value)} className={inputClass} /></label>
      <ErrorText message={errorMessage} /><button type="submit" disabled={isSubmitting || !vehicleID} className={primaryButtonClass}>{isSubmitting ? 'Redirecting to payment…' : 'Continue to payment'}</button>
    </form>
  </div></div>
}

function zoneColor(zoneType: ParkingLocation['zoneType']) {
  return { EXTRA: '#a16207', RED: '#dc2626', BLUE: '#2563eb', WHITE: '#64748b' }[zoneType]
}
