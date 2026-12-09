import type { FeatureCollection, Geometry } from 'geojson'

export type ZoneProperties = { zone_id: string; zone_name: string; description: string }

// Derived from data/gis/parking_zones_illustrative.geojson for browser bundling.
// These are deliberately illustrative, not official parking boundaries.
export const illustrativeNoviSadZones: FeatureCollection<Geometry, ZoneProperties> = {
  type: 'FeatureCollection',
  features: [
    { type: 'Feature', properties: { zone_id: 'EXTRA', zone_name: 'Ekstra zona', description: 'Illustrative central area.' }, geometry: { type: 'Polygon', coordinates: [[[19.842, 45.2577], [19.849, 45.2578], [19.851, 45.261], [19.848, 45.264], [19.841, 45.2635], [19.839, 45.2605], [19.842, 45.2577]]] } },
    { type: 'Feature', properties: { zone_id: 'RED', zone_name: 'Crvena zona', description: 'Illustrative central area.' }, geometry: { type: 'Polygon', coordinates: [[[19.83, 45.252], [19.844, 45.25], [19.856, 45.254], [19.858, 45.264], [19.851, 45.273], [19.839, 45.274], [19.828, 45.266], [19.83, 45.252]]] } },
    { type: 'Feature', properties: { zone_id: 'BLUE', zone_name: 'Plava zona', description: 'Illustrative wider area.' }, geometry: { type: 'Polygon', coordinates: [[[19.812, 45.245], [19.83, 45.239], [19.852, 45.242], [19.867, 45.251], [19.872, 45.267], [19.861, 45.282], [19.842, 45.288], [19.82, 45.28], [19.808, 45.264], [19.812, 45.245]]] } },
    { type: 'Feature', properties: { zone_id: 'WHITE', zone_name: 'Bela zona', description: 'Illustrative outer area.' }, geometry: { type: 'Polygon', coordinates: [[[19.79, 45.231], [19.823, 45.225], [19.858, 45.232], [19.885, 45.248], [19.891, 45.272], [19.876, 45.295], [19.844, 45.302], [19.809, 45.29], [19.786, 45.265], [19.79, 45.231]]] } },
  ],
}
