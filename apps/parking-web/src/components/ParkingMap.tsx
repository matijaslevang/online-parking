import { useEffect } from 'react'
import { CircleMarker, MapContainer, Polyline, TileLayer, Tooltip, useMap } from 'react-leaflet'
import 'leaflet/dist/leaflet.css'
import type { ParkingLocation, SectionGeometry } from '../api/types'
import { zoneDetails } from '../zones'

type LatLng = [number, number]

type ParkingMapProps = {
  locations: ParkingLocation[]
  selectedLocationId: number | null
  addressPoint: LatLng | null
  onSelect: (location: ParkingLocation) => void
}

const noviSadCenter: LatLng = [45.2551, 19.8452]

export function ParkingMap({ locations, selectedLocationId, addressPoint, onSelect }: ParkingMapProps) {
  const selectedLocation = locations.find((location) => location.id === selectedLocationId) ?? null

  return (
    <MapContainer center={noviSadCenter} zoom={14} scrollWheelZoom className="parking-map h-full w-full" aria-label="Parking zones map">
      <TileLayer
        attribution='&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors'
        url="https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png"
      />
      {locations.map((location) =>
        // An approximate section would cover a whole street, so it is drawn only while selected.
        location.id === selectedLocationId || location.geometryApproximate ? null : (
          <SectionShape key={location.id} location={location} selected={false} onSelect={onSelect} />
        ),
      )}
      {/* The selected section is drawn last so it stays on top of the others. */}
      {selectedLocation && <SectionShape location={selectedLocation} selected onSelect={onSelect} />}
      {addressPoint && (
        <CircleMarker center={addressPoint} radius={8} pathOptions={{ color: '#fff', weight: 3, fillColor: '#0f172a', fillOpacity: 1 }}>
          <Tooltip>Searched address</Tooltip>
        </CircleMarker>
      )}
      <FitToSelection location={selectedLocation} addressPoint={addressPoint} />
    </MapContainer>
  )
}

type SectionShapeProps = {
  location: ParkingLocation
  selected: boolean
  onSelect: (location: ParkingLocation) => void
}

function SectionShape({ location, selected, onSelect }: SectionShapeProps) {
  if (!location.geometry) return null

  const color = zoneDetails[location.zoneType].color
  const eventHandlers = { click: () => onSelect(location) }
  const tooltip = (
    <Tooltip sticky>
      <strong>{zoneDetails[location.zoneType].label}</strong> · {location.name}
    </Tooltip>
  )

  if (location.geometry.type === 'Point') {
    return (
      <CircleMarker
        center={toLatLng(location.geometry.coordinates)}
        radius={selected ? 11 : 7}
        pathOptions={{ color: '#fff', weight: 2, fillColor: color, fillOpacity: 1 }}
        eventHandlers={eventHandlers}
      >
        {tooltip}
      </CircleMarker>
    )
  }

  const positions = location.geometry.coordinates.map((line) => line.map(toLatLng))
  return (
    <>
      {selected && <Polyline positions={positions} pathOptions={{ color: '#0f172a', weight: 13, opacity: 0.35 }} />}
      <Polyline
        positions={positions}
        pathOptions={{
          color,
          weight: selected ? 8 : 5,
          opacity: selected ? 1 : 0.85,
          // A dashed line shows the whole street when only part of it is paid parking.
          dashArray: location.geometryApproximate ? '6 8' : undefined,
        }}
        eventHandlers={eventHandlers}
      >
        {tooltip}
      </Polyline>
    </>
  )
}

function FitToSelection({ location, addressPoint }: { location: ParkingLocation | null; addressPoint: LatLng | null }) {
  const map = useMap()

  useEffect(() => {
    const points: LatLng[] = []
    if (location?.geometry) points.push(...geometryPoints(location.geometry))
    if (addressPoint) points.push(addressPoint)
    if (points.length === 0) return

    map.flyToBounds(points, { padding: [80, 80], maxZoom: 17, duration: 0.6 })
  }, [location, addressPoint, map])

  return null
}

function geometryPoints(geometry: SectionGeometry): LatLng[] {
  if (geometry.type === 'Point') return [toLatLng(geometry.coordinates)]
  return geometry.coordinates.flat().map(toLatLng)
}

// GeoJSON stores [longitude, latitude]; Leaflet expects [latitude, longitude].
function toLatLng(coordinate: [number, number]): LatLng {
  return [coordinate[1], coordinate[0]]
}
