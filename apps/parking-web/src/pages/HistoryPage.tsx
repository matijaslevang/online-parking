import { useEffect, useState } from 'react'
import { apiFetch } from '../api/apiFetch'
import type { HistoryEntry } from '../api/types'
import { EmptyState, ErrorText, LoadingText, PageIntro, StatusBadge, cardClass } from '../components/ui'
import { formatPeriod } from '../format'
import { zoneDetails } from '../zones'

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
      <PageIntro title="History">Your past and current parking sessions.</PageIntro>
      {isLoading && <LoadingText />}
      <ErrorText message={errorMessage} />
      {!isLoading && entries.length === 0 && !errorMessage && <EmptyState message="No parking history yet." />}
      {entries.length > 0 && (
        <div className={`overflow-x-auto ${cardClass}`}>
          <table className="w-full min-w-[640px] text-left text-sm">
            <thead className="bg-slate-50 text-xs tracking-wide text-slate-500 uppercase">
              <tr>
                <th className="px-4 py-3 font-semibold">Address</th>
                <th className="px-4 py-3 font-semibold">Vehicle</th>
                <th className="px-4 py-3 font-semibold">Time</th>
                <th className="px-4 py-3 font-semibold">Status</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {entries.map((entry) => {
                const zone = zoneDetails[entry.zoneType]
                return (
                  <tr key={entry.id} className="hover:bg-slate-50">
                    <td className="px-4 py-3">
                      <div className="flex items-center gap-2">
                        <span
                          title={zone.label}
                          className="h-2.5 w-2.5 shrink-0 rounded-full"
                          style={{ backgroundColor: zone.color }}
                        />
                        <span className="font-medium text-slate-900">{entry.streetRange}</span>
                      </div>
                      <p className="ml-4.5 text-xs text-slate-500">{zone.label}</p>
                    </td>
                    <td className="px-4 py-3">
                      <span className="font-mono font-semibold tracking-wider text-slate-800">{entry.licencePlate}</span>
                      {entry.vehicleLabel && <span className="ml-2 text-slate-500">{entry.vehicleLabel}</span>}
                    </td>
                    <td className="px-4 py-3 whitespace-nowrap">{formatPeriod(entry.startsAt, entry.expiresAt, entry.timeZone)}</td>
                    <td className="px-4 py-3">
                      <StatusBadge status={entry.status} />
                    </td>
                  </tr>
                )
              })}
            </tbody>
          </table>
        </div>
      )}
    </section>
  )
}
