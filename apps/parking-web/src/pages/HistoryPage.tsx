import { useEffect, useState } from 'react'
import { apiFetch } from '../api/apiFetch'
import type { HistoryEntry } from '../api/types'
import { EmptyState, ErrorText, LoadingText, PageIntro, StatusBadge } from '../components/ui'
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
        <div className="overflow-x-auto rounded border border-slate-200 bg-white">
          <table className="w-full min-w-[760px] text-left text-sm">
            <thead className="bg-slate-100 text-slate-600">
              <tr>
                <th className="p-3 font-medium">Parking location</th>
                <th className="p-3 font-medium">Vehicle</th>
                <th className="p-3 font-medium">Period</th>
                <th className="p-3 font-medium">Status</th>
                <th className="p-3 font-medium">Payments</th>
              </tr>
            </thead>
            <tbody>
              {entries.map((entry) => (
                <tr key={entry.id} className="border-t border-slate-200 align-top">
                  <td className="p-3">
                    <p className="font-medium">{entry.parkingLocationName}</p>
                    <p className="text-slate-500">{entry.streetRange}</p>
                  </td>
                  <td className="p-3">
                    <p className="font-mono tracking-wide">{entry.licencePlate}</p>
                    {entry.vehicleLabel && <p className="text-slate-500">{entry.vehicleLabel}</p>}
                    <p className="text-slate-500">
                      {entry.extensionCount} {entry.extensionCount === 1 ? 'extension' : 'extensions'}
                    </p>
                  </td>
                  <td className="p-3">
                    <p>{formatInstant(entry.startsAt, entry.timeZone)}</p>
                    <p className="text-slate-500">until {formatInstant(entry.expiresAt, entry.timeZone)}</p>
                  </td>
                  <td className="p-3">
                    <StatusBadge status={entry.status} />
                  </td>
                  <td className="p-3">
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
