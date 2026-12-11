import { useEffect, useState, type FormEvent } from 'react'
import { apiFetch } from '../api/apiFetch'
import type { Vehicle } from '../api/types'
import {
  EmptyState,
  ErrorText,
  LoadingText,
  PageIntro,
  cardClass,
  dangerButtonClass,
  inputClass,
  labelClass,
  primaryButtonClass,
  secondaryButtonClass,
} from '../components/ui'

const emptyForm = { licencePlate: '', label: '' }

export function VehiclesPage() {
  const [vehicles, setVehicles] = useState<Vehicle[]>([])
  const [form, setForm] = useState(emptyForm)
  const [editingId, setEditingId] = useState<number | null>(null)
  const [errorMessage, setErrorMessage] = useState('')
  const [isLoading, setIsLoading] = useState(true)
  const [isSubmitting, setIsSubmitting] = useState(false)

  useEffect(() => {
    apiFetch<Vehicle[]>('/vehicles')
      .then(setVehicles)
      .catch((error: Error) => setErrorMessage(error.message))
      .finally(() => setIsLoading(false))
  }, [])

  function beginEdit(vehicle: Vehicle) {
    setEditingId(vehicle.id)
    setForm({ licencePlate: vehicle.licencePlate, label: vehicle.label })
    setErrorMessage('')
  }

  function cancelEdit() {
    setEditingId(null)
    setForm(emptyForm)
    setErrorMessage('')
  }

  async function handleSubmit(event: FormEvent) {
    event.preventDefault()
    setErrorMessage('')
    setIsSubmitting(true)

    try {
      if (editingId === null) {
        const created = await apiFetch<Vehicle>('/vehicles', { method: 'POST', body: form })
        setVehicles([created, ...vehicles])
      } else {
        const updated = await apiFetch<Vehicle>(`/vehicles/${editingId}`, { method: 'PATCH', body: form })
        setVehicles(vehicles.map((vehicle) => (vehicle.id === updated.id ? updated : vehicle)))
        setEditingId(null)
      }
      setForm(emptyForm)
    } catch (error) {
      setErrorMessage((error as Error).message)
    } finally {
      setIsSubmitting(false)
    }
  }

  async function handleRemove(vehicle: Vehicle) {
    const label = vehicle.label ? ` (${vehicle.label})` : ''
    if (!window.confirm(`Remove vehicle ${vehicle.licencePlate}${label}?`)) return

    setErrorMessage('')
    setIsSubmitting(true)
    try {
      await apiFetch<void>(`/vehicles/${vehicle.id}`, { method: 'DELETE' })
      setVehicles(vehicles.filter((item) => item.id !== vehicle.id))
      if (editingId === vehicle.id) cancelEdit()
    } catch (error) {
      setErrorMessage((error as Error).message)
    } finally {
      setIsSubmitting(false)
    }
  }

  return (
    <section>
      <PageIntro title="Vehicles">Save the licence plates you use when buying parking.</PageIntro>
      <div className="grid items-start gap-6 lg:grid-cols-[minmax(0,22rem)_1fr]">
        <form onSubmit={handleSubmit} className={`space-y-4 p-5 ${cardClass}`}>
          <h2 className="text-base font-semibold text-slate-900">{editingId === null ? 'Add vehicle' : 'Edit vehicle'}</h2>
          <label className={labelClass}>
            Licence plate
            <input
              required
              spellCheck={false}
              value={form.licencePlate}
              onChange={(event) => setForm({ ...form, licencePlate: event.target.value })}
              placeholder="BG 123 AA"
              className={inputClass}
            />
            <span className="text-xs font-normal text-slate-500">Spaces and hyphens are ignored.</span>
          </label>
          <label className={labelClass}>
            Label
            <input
              value={form.label}
              maxLength={40}
              onChange={(event) => setForm({ ...form, label: event.target.value })}
              placeholder="Optional, for example Home"
              className={inputClass}
            />
          </label>
          <div className="flex gap-2">
            <button type="submit" disabled={isSubmitting} className={primaryButtonClass}>
              {editingId === null ? 'Add' : 'Save'}
            </button>
            {editingId !== null && (
              <button type="button" onClick={cancelEdit} disabled={isSubmitting} className={secondaryButtonClass}>
                Cancel
              </button>
            )}
          </div>
          <ErrorText message={errorMessage} />
        </form>

        <div className="space-y-3">
          {isLoading && <LoadingText />}
          {!isLoading && vehicles.length === 0 && <EmptyState message="You have not added a vehicle yet." />}
          {vehicles.length > 0 && (
            <ul className={`divide-y divide-slate-100 ${cardClass}`}>
              {vehicles.map((vehicle) => (
                <li key={vehicle.id} className="flex items-center justify-between gap-4 px-5 py-4">
                  <div>
                    <p className="inline-block rounded-md border border-slate-300 bg-slate-50 px-2 py-0.5 font-mono text-sm font-semibold tracking-wider text-slate-800">
                      {vehicle.licencePlate}
                    </p>
                    {vehicle.label && <p className="mt-1 text-sm text-slate-500">{vehicle.label}</p>}
                  </div>
                  <div className="flex gap-2">
                    <button type="button" onClick={() => beginEdit(vehicle)} disabled={isSubmitting} className={secondaryButtonClass}>
                      Edit
                    </button>
                    <button type="button" onClick={() => handleRemove(vehicle)} disabled={isSubmitting} className={dangerButtonClass}>
                      Remove
                    </button>
                  </div>
                </li>
              ))}
            </ul>
          )}
        </div>
      </div>
    </section>
  )
}
