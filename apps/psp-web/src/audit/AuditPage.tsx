import { useCallback, useEffect, useState } from 'react'
import { apiFetch } from '../api/apiFetch'
import { PageHeader } from '../components/PageHeader'

type AuditEvent = {
  id: number
  eventType: string
  actorType: string
  actorId: string
  entityType: string
  entityId: string
  outcome: string
  origin: string
  details: string
  createdAt: string
}

const eventTypes = [
  'TRANSACTION_CREATED',
  'TRANSACTION_STATUS_CHANGED',
  'REFUND_REQUESTED',
  'REFUND_COMPLETED',
  'REFUND_FAILED',
  'UNBOOKED_REFUND_CREATED',
  'API_AUTH_FAILED',
  'CLIENT_CREATED',
  'CLIENT_ACTIVE_CHANGED',
  'SETTINGS_UPDATED',
  'API_KEY_REGENERATED',
  'CALLBACK_SECRET_REGENERATED',
  'BANK_NOTIFICATION_RECEIVED',
  'BANK_NOTIFICATION_REJECTED',
  'AUDIT_LOG_VIEWED',
]

const limits = ['50', '100', '200', '500']

export function AuditPage() {
  const [events, setEvents] = useState<AuditEvent[]>([])
  const [eventType, setEventType] = useState('')
  const [entityId, setEntityId] = useState('')
  const [limit, setLimit] = useState('100')
  const [errorMessage, setErrorMessage] = useState('')
  const [isLoading, setIsLoading] = useState(false)

  const loadEvents = useCallback(async () => {
    setErrorMessage('')
    setIsLoading(true)

    const query = new URLSearchParams({ limit })
    if (eventType) query.set('eventType', eventType)
    if (entityId.trim()) query.set('entityId', entityId.trim())

    try {
      setEvents(await apiFetch<AuditEvent[]>(`/audit-events?${query.toString()}`))
    } catch (error) {
      setErrorMessage((error as Error).message)
    } finally {
      setIsLoading(false)
    }
  }, [eventType, entityId, limit])

  useEffect(() => {
    loadEvents()
  }, [])

  return (
    <section className="space-y-6">
      <PageHeader
        title="Audit log"
        description="Every transaction change, admin action and failed authentication. Rows cannot be changed or deleted. Opening this page is logged too."
      />

      <div className="card p-6">
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-4">
          <label className="flex flex-col gap-1.5">
            <span className="field-label">Event type</span>
            <select value={eventType} onChange={(event) => setEventType(event.target.value)} className="input">
              <option value="">All events</option>
              {eventTypes.map((type) => (
                <option key={type} value={type}>
                  {type}
                </option>
              ))}
            </select>
          </label>
          <label className="flex flex-col gap-1.5 sm:col-span-2">
            <span className="field-label">Entity id (transaction id, client id...)</span>
            <input value={entityId} onChange={(event) => setEntityId(event.target.value)} className="input" />
          </label>
          <label className="flex flex-col gap-1.5">
            <span className="field-label">Rows</span>
            <select value={limit} onChange={(event) => setLimit(event.target.value)} className="input">
              {limits.map((value) => (
                <option key={value} value={value}>
                  {value}
                </option>
              ))}
            </select>
          </label>
        </div>
        <div className="mt-5 flex items-center gap-4">
          <button onClick={loadEvents} disabled={isLoading} className="btn-primary">
            {isLoading ? 'Loading...' : 'Search'}
          </button>
          {errorMessage && <p className="text-sm text-red-600">{errorMessage}</p>}
        </div>
      </div>

      <div className="card overflow-x-auto">
        <table className="w-full text-left text-sm">
          <thead className="bg-slate-50">
            <tr>
              <th className="table-header">Time</th>
              <th className="table-header">Event</th>
              <th className="table-header">Actor</th>
              <th className="table-header">Entity</th>
              <th className="table-header">Outcome</th>
              <th className="table-header">Origin</th>
              <th className="table-header">Details</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-100">
            {events.map((event) => (
              <tr key={event.id} className="hover:bg-slate-50">
                <td className="table-cell whitespace-nowrap">{new Date(event.createdAt).toLocaleString()}</td>
                <td className="table-cell font-mono text-xs">{event.eventType}</td>
                <td className="table-cell">
                  <p className="text-xs text-slate-500">{event.actorType}</p>
                  <p className="font-mono text-xs break-all">{event.actorId}</p>
                </td>
                <td className="table-cell">
                  <p className="text-xs text-slate-500">{event.entityType}</p>
                  <p className="font-mono text-xs break-all">{event.entityId}</p>
                </td>
                <td className={`table-cell font-medium ${event.outcome === 'FAILURE' ? 'text-red-600' : 'text-emerald-700'}`}>
                  {event.outcome}
                </td>
                <td className="table-cell font-mono text-xs">{event.origin}</td>
                <td className="table-cell text-xs break-all">{event.details}</td>
              </tr>
            ))}
            {events.length === 0 && (
              <tr>
                <td colSpan={7} className="px-4 py-10 text-center text-slate-500">
                  No events found.
                </td>
              </tr>
            )}
          </tbody>
        </table>
      </div>
    </section>
  )
}