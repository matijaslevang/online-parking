import { useEffect, useState } from 'react'
import { apiFetch } from '../api/apiFetch'
import type { HistoryEntry } from '../api/types'
import { EmptyState, ErrorText, LoadingText, PageIntro, StatusBadge, cardClass } from '../components/ui'
import { formatInstant, formatMoney } from '../format'

export function HistoryPage() {
  const [entries, setEntries] = useState<HistoryEntry[]>([])
  const [errorMessage, setErrorMessage] = useState('')
  const [isLoading, setIsLoading] = useState(true)

  useEffect(() => {
    apiFetch<HistoryEntry[]>('/history')
      .then(setEntries)
      .catch((error: Error) => setErrorMessage(error.message))
      .finally(() => setIsLoading(false))
  }, [])

  return (
    <section>
      <PageIntro title="History">Parking sessions and the payment attempts linked to them.</PageIntro>
      {isLoading && <LoadingText />}
      <ErrorText message={errorMessage} />
      {!isLoading && entries.length === 0 && !errorMessage && <EmptyState message="No parking history yet." />}
      {entries.length > 0 && (
        <div className={`overflow-x-auto ${cardClass}`}>
          <table className="w-full min-w-[760px] text-left text-sm">
            <thead className="bg-slate-50 text-xs tracking-wide text-slate-500 uppercase">
              <tr>
                <th className="px-4 py-3 font-semibold">Parking location</th>
                <th className="px-4 py-3 font-semibold">Vehicle</th>
                <th className="px-4 py-3 font-semibold">Period</th>
                <th className="px-4 py-3 font-semibold">Status</th>
                <th className="px-4 py-3 font-semibold">Payments</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {entries.map((entry) => (
                <tr key={entry.id} className="align-top hover:bg-slate-50">
                  <td className="px-4 py-3">
                    <p className="font-medium text-slate-900">{entry.parkingLocationName}</p>
                    <p className="text-slate-500">{entry.streetRange}</p>
                  </td>
                  <td className="px-4 py-3">
                    <p className="font-mono font-semibold tracking-wider text-slate-800">{entry.licencePlate}</p>
                    {entry.vehicleLabel && <p className="text-slate-500">{entry.vehicleLabel}</p>}
                    <p className="text-slate-500">
                      {entry.extensionCount} {entry.extensionCount === 1 ? 'extension' : 'extensions'}
                    </p>
                  </td>
                  <td className="px-4 py-3">
                    <p>{formatInstant(entry.startsAt, entry.timeZone)}</p>
                    <p className="text-slate-500">until {formatInstant(entry.expiresAt, entry.timeZone)}</p>
                  </td>
                  <td className="px-4 py-3">
                    <StatusBadge status={entry.status} />
                  </td>
                  <td className="px-4 py-3">
                    {entry.payments.length === 0 && <span className="text-slate-400">None</span>}
                    <ul className="space-y-2">
                      {entry.payments.map((payment) => (
                        <li key={payment.merchantOrderId}>
                          <div className="flex flex-wrap items-center gap-2">
                            <StatusBadge status={payment.status} />
                            <span>{formatMoney(payment.amountMinor, payment.currency)}</span>
                          </div>
                          <p className="text-xs text-slate-500">{payment.merchantOrderId}</p>
                        </li>
                      ))}
                    </ul>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </section>
  )
}
