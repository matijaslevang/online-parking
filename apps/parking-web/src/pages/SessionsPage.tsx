import { useEffect, useState, type FormEvent } from 'react'
import { apiFetch } from '../api/apiFetch'
import { redirectToPayment } from '../api/payment'
import type { ActiveSession, ParkingOrder } from '../api/types'
import { EmptyState, ErrorText, LoadingText, PageIntro, inputClass, primaryButtonClass, secondaryButtonClass } from '../components/ui'
import { formatInstant, formatMoney, formatRemaining } from '../format'
export function SessionsPage() {
  const [sessions, setSessions] = useState<ActiveSession[]>([])
  const [errorMessage, setErrorMessage] = useState('')
  const [isLoading, setIsLoading] = useState(true)
  const [extensionSession, setExtensionSession] = useState<ActiveSession | null>(null)
  const [currentTime, setCurrentTime] = useState(() => Date.now())

  useEffect(() => {
    let cancelled = false

    async function load() {
      try {
        const next = await apiFetch<ActiveSession[]>('/sessions')
        if (!cancelled) {
          setSessions(next)
          setErrorMessage('')
        }
      } catch (error) {
        if (!cancelled) setErrorMessage((error as Error).message)
      } finally {
        if (!cancelled) setIsLoading(false)
      }
    }

    load()
    const timer = window.setInterval(load, 30000)
    return () => {
      cancelled = true
      window.clearInterval(timer)
    }
  }, [])

  useEffect(() => {
    const timer = window.setInterval(() => setCurrentTime(Date.now()), 1000)
    return () => window.clearInterval(timer)
  }, [])

  return (
    <section>
      <PageIntro title="Active parking">Remaining time comes from the server and refreshes while this page is open.</PageIntro>
      {isLoading && <LoadingText />}
      <ErrorText message={errorMessage} />
      {!isLoading && sessions.length === 0 && !errorMessage && (
        <EmptyState message="You have no active parking sessions." />
      )}
      <div className="grid gap-4">
        {sessions.map((session) => (
          <article key={session.id} className="rounded border border-slate-200 bg-white p-5">
            <div className="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
              <div>
                <h3 className="text-lg font-semibold">{session.parkingLocationName}</h3>
                <p className="text-sm text-slate-500">{session.streetRange}</p>
                <p className="mt-2 font-mono text-sm tracking-wide">{session.licencePlate}</p>
                {session.vehicleLabel && <p className="text-sm text-slate-500">{session.vehicleLabel}</p>}
              </div>
              <div className="sm:text-right">
                <p className="text-2xl font-semibold">{formatRemaining(Math.max(0, Math.floor((new Date(session.expiresAt).getTime() - currentTime) / 1000)))}</p>
                <p className="text-sm text-slate-500">until {formatInstant(session.expiresAt, session.timeZone)}</p>
              </div>
            </div>
            <dl className="mt-4 grid gap-3 text-sm sm:grid-cols-3">
              <div>
                <dt className="text-slate-500">Started</dt>
                <dd>{formatInstant(session.startsAt, session.timeZone)}</dd>
              </div>
              <div>
                <dt className="text-slate-500">Extensions used</dt>
                <dd>{session.extensionCount}</dd>
              </div>
              <div>
                <dt className="text-slate-500">Extensions left</dt>
                <dd>{session.extensionAllowed ? session.extensionsRemaining : 'Not allowed'}</dd>
              </div>
            </dl>
            {session.extensionAllowed && session.extensionsRemaining > 0 && <button type="button" className={`mt-4 ${primaryButtonClass}`} onClick={() => setExtensionSession(session)}>Extend parking</button>}
          </article>
        ))}
      </div>
      {extensionSession && <ExtensionPanel session={extensionSession} onClose={() => setExtensionSession(null)} />}
    </section>
  )
}

function ExtensionPanel({ session, onClose }: { session: ActiveSession; onClose: () => void }) {
  const [duration, setDuration] = useState(String(session.minDurationMinutes))
  const [errorMessage, setErrorMessage] = useState('')
  const [isSubmitting, setIsSubmitting] = useState(false)
  const [createdOrder, setCreatedOrder] = useState<ParkingOrder | null>(null)
  async function submit(event: FormEvent) {
    event.preventDefault()
    setErrorMessage('')
    setIsSubmitting(true)
    try {
      // After a failed payment start, the retry reuses the order that was already created.
      let order = createdOrder
      if (!order) {
        order = await apiFetch<ParkingOrder>(`/sessions/${session.id}/extensions`, { method: 'POST', body: { durationMinutes: Number(duration), idempotencyKey: crypto.randomUUID() } })
        setCreatedOrder(order)
      }
      await redirectToPayment(order)
    } catch (error) {
      setErrorMessage((error as Error).message)
      setIsSubmitting(false)
    }
  }
  return <div className="fixed inset-0 z-1000 overflow-y-auto bg-slate-950/40 p-4"><div className="mx-auto mt-10 max-w-lg rounded bg-white p-6 shadow-xl"><div className="flex items-start justify-between gap-4"><div><h3 className="text-lg font-semibold">Extend parking</h3><p className="text-sm text-slate-500">{session.parkingLocationName} · expires {formatInstant(session.expiresAt, session.timeZone)}</p></div><button type="button" onClick={onClose} className="text-slate-500">Close</button></div>{createdOrder && <p className="mt-5 rounded bg-slate-100 p-4 text-sm text-slate-700">Total: {formatMoney(createdOrder.amountMinor, createdOrder.currency)}</p>}<form onSubmit={submit} className="mt-5 space-y-4"><p className="text-sm text-slate-600">The server checks that the session is active, extension is permitted, its limit is not reached, and the added time fits the maximum parking duration.</p><label className="flex flex-col gap-1 text-sm">Additional duration (minutes)<input required disabled={createdOrder !== null} type="number" min={session.minDurationMinutes} max={session.maxDurationMinutes} value={duration} onChange={(event) => setDuration(event.target.value)} className={inputClass} /></label>{errorMessage && <p className="text-sm text-red-600">{errorMessage}</p>}<div className="flex gap-2"><button type="submit" disabled={isSubmitting} className={primaryButtonClass}>{isSubmitting ? 'Redirecting to payment…' : 'Continue to payment'}</button><button type="button" onClick={onClose} className={secondaryButtonClass}>Cancel</button></div></form></div></div>
}
