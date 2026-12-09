import { CircleMarker, MapContainer, Polyline, TileLayer, Tooltip, useMap } from 'react-leaflet'
import { useEffect } from 'react'
import 'leaflet/dist/leaflet.css'
import type { MapSegment, ParkingLocation } from '../api/types'

const colors: Record<string, string> = { EXTRA: '#a16207', RED: '#dc2626', BLUE: '#2563eb', WHITE: '#64748b' }

type NoviSadZoneMapProps = { locations: ParkingLocation[]; selectedLocationID: number | null; mapSegment: MapSegment | null }

export function NoviSadZoneMap({ locations, selectedLocationID, mapSegment }: NoviSadZoneMapProps) {
	const selectedLocation = locations.find((location) => location.id === selectedLocationID) ?? null
  return (
    <div className="overflow-hidden rounded border border-slate-200 bg-white">
      <MapContainer center={[45.257, 19.835]} zoom={13} scrollWheelZoom className="h-[32rem] w-full" aria-label="Approximate parking street-range map">
        <TileLayer attribution='&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors' url="https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png" />
        {selectedLocation && mapSegment && <StreetRange location={selectedLocation} segment={mapSegment} />}
        {mapSegment && <SelectedRangeView segment={mapSegment} />}
      </MapContainer>
    </div>
  )
}

function StreetRange({ location, segment }: { location: ParkingLocation; segment: MapSegment }) {
  const color = colors[location.zoneType]
  const positions: [number, number][] = [[segment.start.latitude, segment.start.longitude], [segment.end.latitude, segment.end.longitude]]
  const midpoint: [number, number] = [(segment.start.latitude + segment.end.latitude) / 2, (segment.start.longitude + segment.end.longitude) / 2]

  return <>
    <Polyline positions={positions} pathOptions={{ color, weight: 8, opacity: 1 }}>
      <Tooltip sticky>{location.street}, {location.streetFrom} – {location.streetTo}</Tooltip>
    </Polyline>
    <CircleMarker center={midpoint} radius={9} pathOptions={{ color: '#fff', fillColor: color, fillOpacity: 1, weight: 3 }}>
      <Tooltip>{location.zoneType} zone</Tooltip>
    </CircleMarker>
  </>
}

function SelectedRangeView({ segment }: { segment: MapSegment }) {
  const map = useMap()
  useEffect(() => {
    map.fitBounds([[segment.start.latitude, segment.start.longitude], [segment.end.latitude, segment.end.longitude]], { padding: [80, 80], maxZoom: 16 })
	}, [segment, map])
  return null
}
