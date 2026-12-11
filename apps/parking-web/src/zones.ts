import type { ZoneType } from './api/types'

// Colors used on the map and in badges. The white zone is drawn in grey so it is visible on the map.
export const zoneDetails: Record<ZoneType, { label: string; color: string }> = {
  EXTRA: { label: 'Extra zone', color: '#9333ea' },
  RED: { label: 'Red zone', color: '#dc2626' },
  BLUE: { label: 'Blue zone', color: '#2563eb' },
  WHITE: { label: 'White zone', color: '#64748b' },
}

export const zoneOrder: ZoneType[] = ['EXTRA', 'RED', 'BLUE', 'WHITE']
