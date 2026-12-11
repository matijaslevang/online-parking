import { useEffect, useState, type FormEvent } from 'react'
import { apiFetch } from '../api/apiFetch'
import type { AddressLookup, ParkingLocation, ZoneType } from '../api/types'
import { ParkingMap } from '../components/ParkingMap'
import { PurchasePanel } from '../components/PurchasePanel'
import { ErrorText, cardClass, inputClass, primaryButtonClass } from '../components/ui'
import { formatExtensionPolicy, formatMinuteOfDay, formatMinutes, formatMoney, formatRateUnit } from '../format'
import { findStreetMatches, looksLikeAddress } from '../search'
import { zoneDetails, zoneOrder } from '../zones'

type AddressResult = {
  lookup: AddressLookup
  locations: ParkingLocation[]
}

export function ZonesPage() {
  const [locations, setLocations] = useState<ParkingLocation[]>([])
  const [isLoading, setIsLoading] = useState(true)
  const [errorMessage, setErrorMessage] = useState('')
  const [visibleZones, setVisibleZones] = useState<ZoneType[]>(zoneOrder)
  const [selectedLocationId, setSelectedLocationId] = useState<number | null>(null)
  const [purchaseLocation, setPurchaseLocation] = useState<ParkingLocation | null>(null)

  const [query, setQuery] = useState('')
  const [addressResult, setAddressResult] = useState<AddressResult | null>(null)
  const [searchErrorMessage, setSearchErrorMessage] = useState('')
  const [isSearching, setIsSearching] = useState(false)

  useEffect(() => {
    apiFetch<ParkingLocation[]>('/parking-locations')
      .then(setLocations)
      .catch((error: Error) => setErrorMessage(error.message))
      .finally(() => setIsLoading(false))
  }, [])

  const visibleLocations = locations.filter((location) => visibleZones.includes(location.zoneType))
  const selectedLocation = locations.find((location) => location.id === selectedLocationId) ?? null
  const streetMatches = query.trim().length >= 2 && !looksLikeAddress(query) ? findStreetMatches(locations, query, 8) : []

  function toggleZone(zone: ZoneType) {
    setVisibleZones(visibleZones.includes(zone) ? visibleZones.filter((item) => item !== zone) : [...visibleZones, zone])
  }

  function selectLocation(location: ParkingLocation) {
    setSelectedLocationId(location.id)
    if (!visibleZones.includes(location.zoneType)) {
      setVisibleZones([...visibleZones, location.zoneType])
    }
  }

  function changeQuery(value: string) {
    setQuery(value)
    setAddressResult(null)
    setSearchErrorMessage('')
  }

  async function handleSearch(event: FormEvent) {
    event.preventDefault()
    if (streetMatches.length > 0) {
      selectLocation(streetMatches[0])
      return
    }
    if (query.trim().length < 3) return

    setIsSearching(true)
    setSearchErrorMessage('')
    try {
      const lookup = await apiFetch<AddressLookup>(`/address-lookup?q=${encodeURIComponent(query.trim())}`)
      const matchedLocations = lookup.matches
        .map((match) => locations.find((location) => location.id === match.parkingLocationId))
        .filter((location) => location !== undefined)
      setAddressResult({ lookup, locations: matchedLocations })
      setSelectedLocationId(matchedLocations[0]?.id ?? null)
    } catch (error) {
      setAddressResult(null)
      setSearchErrorMessage((error as Error).message)
    } finally {
      setIsSearching(false)
    }
  }

  const addressPoint: [number, number] | null = addressResult
    ? [addressResult.lookup.point.latitude, addressResult.lookup.point.longitude]
    : null

  return (
    <section>
      <div className="mb-6">
        <h1 className="text-2xl font-semibold text-slate-900">Find parking</h1>
        <p className="mt-1 text-sm text-slate-500">
          Search for a street or an address to see its parking zone, or click a street on the map.
        </p>
      </div>
      <ErrorText message={errorMessage} />

      <div className="grid gap-6 lg:grid-cols-[minmax(0,24rem)_1fr]">
        <div className="space-y-4">
          <form onSubmit={handleSearch} className={`p-4 ${cardClass}`}>
            <label className="text-sm font-medium text-slate-700" htmlFor="parking-search">
              Street or address
            </label>
            <div className="mt-1.5 flex gap-2">
              <input
                id="parking-search"
                type="search"
                value={query}
                onChange={(event) => changeQuery(event.target.value)}
                placeholder="e.g. Dunavska or Dunavska 12"
                autoComplete="off"
                className={inputClass}
              />
              <button type="submit" disabled={isSearching || query.trim().length < 2} className={primaryButtonClass}>
                {isSearching ? 'Searching…' : 'Search'}
              </button>
            </div>
            <p className="mt-2 text-xs text-slate-500">Add a house number to search for an exact address.</p>

            {streetMatches.length > 0 && (
              <ul className="mt-3 divide-y divide-slate-100 overflow-hidden rounded-lg border border-slate-200">
                {streetMatches.map((location) => (
                  <li key={location.id}>
                    <LocationButton location={location} onSelect={selectLocation} selected={location.id === selectedLocationId} />
                  </li>
                ))}
              </ul>
            )}
            {query.trim().length >= 2 && !looksLikeAddress(query) && streetMatches.length === 0 && !isLoading && (
              <p className="mt-3 text-sm text-slate-500">
                No paid parking street matches. Press Search to look it up as an address.
              </p>
            )}

            {searchErrorMessage && (
              <div className="mt-3">
                <ErrorText message={searchErrorMessage} />
              </div>
            )}
            {addressResult && <AddressResultView result={addressResult} selectedLocationId={selectedLocationId} onSelect={selectLocation} />}
          </form>

          {selectedLocation ? (
            <LocationDetails location={selectedLocation} onBuy={() => setPurchaseLocation(selectedLocation)} />
          ) : (
            <div className={`p-5 text-sm text-slate-500 ${cardClass}`}>
              {isLoading ? 'Loading parking zones…' : `${locations.length} paid parking sections. Select one to see its price and rules.`}
            </div>
          )}
        </div>

        <div className={`relative h-[70vh] min-h-[28rem] overflow-hidden ${cardClass}`}>
          <ParkingMap
            locations={visibleLocations}
            selectedLocationId={selectedLocationId}
            addressPoint={addressPoint}
            onSelect={selectLocation}
          />
          <ZoneLegend locations={locations} visibleZones={visibleZones} onToggle={toggleZone} />
        </div>
      </div>

      {purchaseLocation && <PurchasePanel location={purchaseLocation} onClose={() => setPurchaseLocation(null)} />}
    </section>
  )
}

function AddressResultView({
  result,
  selectedLocationId,
  onSelect,
}: {
  result: AddressResult
  selectedLocationId: number | null
  onSelect: (location: ParkingLocation) => void
}) {
  const distances = new Map(result.lookup.matches.map((match) => [match.parkingLocationId, match.distanceMeters]))

  return (
    <div className="mt-3 space-y-2">
      <p className="text-xs text-slate-500">{result.lookup.displayName}</p>
      {result.locations.length === 0 ? (
        <p className="rounded-lg border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-800">
          This address is not in a paid parking zone. No zone street is within 60 m.
        </p>
      ) : (
        <ul className="divide-y divide-slate-100 overflow-hidden rounded-lg border border-slate-200">
          {result.locations.map((location) => (
            <li key={location.id}>
              <LocationButton
                location={location}
                onSelect={onSelect}
                selected={location.id === selectedLocationId}
                note={`${distances.get(location.id)} m away`}
              />
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}

type LocationButtonProps = {
  location: ParkingLocation
  selected: boolean
  note?: string
  onSelect: (location: ParkingLocation) => void
}

function LocationButton({ location, selected, note, onSelect }: LocationButtonProps) {
  return (
    <button
      type="button"
      onClick={() => onSelect(location)}
      className={`flex w-full items-center gap-3 px-3 py-2 text-left text-sm transition ${selected ? 'bg-blue-50' : 'hover:bg-slate-50'}`}
    >
      <ZoneDot zone={location.zoneType} />
      <span className="min-w-0 flex-1">
        <span className="block truncate font-medium text-slate-900">{location.name}</span>
        <span className="block text-xs text-slate-500">
          {zoneDetails[location.zoneType].label}
          {note && ` · ${note}`}
        </span>
      </span>
    </button>
  )
}

function LocationDetails({ location, onBuy }: { location: ParkingLocation; onBuy: () => void }) {
  const zone = zoneDetails[location.zoneType]
  const rate = location.rateBands[0]

  return (
    <article className={`p-5 ${cardClass}`}>
      <span
        className="inline-flex items-center rounded-full px-2.5 py-1 text-xs font-semibold text-white"
        style={{ backgroundColor: zone.color }}
      >
        {zone.label}
      </span>
      <h2 className="mt-3 text-lg font-semibold text-slate-900">{location.street}</h2>
      {location.name !== location.street && <p className="text-sm text-slate-500">{location.name}</p>}

      {rate && (
        <p className="mt-4 text-2xl font-semibold text-slate-900">
          {formatMoney(rate.amountMinor, rate.currency)}{' '}
          <span className="text-sm font-normal text-slate-500">{formatRateUnit(rate.unitMinutes)}</span>
        </p>
      )}

      <dl className="mt-4 grid grid-cols-2 gap-3 rounded-lg bg-slate-50 p-3 text-sm">
        <div>
          <dt className="text-slate-500">Charging hours</dt>
          <dd className="text-slate-900">
            {formatMinuteOfDay(location.chargingStartMinute)}–{formatMinuteOfDay(location.chargingEndMinute)}
          </dd>
        </div>
        <div>
          <dt className="text-slate-500">Time limit</dt>
          <dd className="text-slate-900">{formatMinutes(location.maxTotalDurationMinutes)}</dd>
        </div>
        <div>
          <dt className="text-slate-500">Per purchase</dt>
          <dd className="text-slate-900">
            {formatMinutes(location.minDurationMinutes)} – {formatMinutes(location.maxDurationMinutes)}
          </dd>
        </div>
        <div>
          <dt className="text-slate-500">Extension</dt>
          <dd className="text-slate-900">{formatExtensionPolicy(location.extensionAllowed, location.maxExtensionCount)}</dd>
        </div>
      </dl>

      {location.geometryApproximate && (
        <p className="mt-3 rounded-lg bg-amber-50 px-3 py-2 text-xs text-amber-800">
          The exact spot is not on the map. The dashed line shows the whole street; only the described place is in the
          zone.
        </p>
      )}
      {location.lotCodes.length > 0 && (
        <p className="mt-3 text-xs text-slate-500">Parking lot code: {location.lotCodes.join(', ')}</p>
      )}

      <button type="button" onClick={onBuy} className={`mt-5 w-full ${primaryButtonClass}`}>
        Buy parking
      </button>
    </article>
  )
}

type ZoneLegendProps = {
  locations: ParkingLocation[]
  visibleZones: ZoneType[]
  onToggle: (zone: ZoneType) => void
}

function ZoneLegend({ locations, visibleZones, onToggle }: ZoneLegendProps) {
  return (
    <div className="absolute top-3 right-3 z-1000 w-52 rounded-xl border border-slate-200 bg-white/95 p-3 shadow-md backdrop-blur">
      <p className="mb-2 text-xs font-semibold tracking-wide text-slate-500 uppercase">Zones</p>
      <ul className="space-y-1">
        {zoneOrder.map((zone) => {
          const zoneLocations = locations.filter((location) => location.zoneType === zone)
          const rate = zoneLocations[0]?.rateBands[0]
          const visible = visibleZones.includes(zone)
          return (
            <li key={zone}>
              <label className="flex cursor-pointer items-center gap-2 rounded-md px-1.5 py-1 text-sm hover:bg-slate-50">
                <input type="checkbox" checked={visible} onChange={() => onToggle(zone)} className="accent-blue-600" />
                <ZoneDot zone={zone} />
                <span className={`flex-1 ${visible ? 'text-slate-900' : 'text-slate-400'}`}>{zoneDetails[zone].label}</span>
                {rate && <span className="text-xs text-slate-500">{formatMoney(rate.amountMinor, rate.currency)}</span>}
              </label>
            </li>
          )
        })}
      </ul>
      <p className="mt-2 border-t border-slate-100 pt-2 text-xs text-slate-400">Prices per hour</p>
    </div>
  )
}

function ZoneDot({ zone }: { zone: ZoneType }) {
  return <span className="h-2.5 w-2.5 shrink-0 rounded-full" style={{ backgroundColor: zoneDetails[zone].color }} />
}
