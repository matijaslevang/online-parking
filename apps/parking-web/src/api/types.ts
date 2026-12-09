export type CurrentUser = {
  id: string
  username: string
  email: string
  name: string
  roles: string[]
}

export type Vehicle = {
  id: number
  licencePlate: string
  label: string
  createdAt: string
}

export type RateBand = {
  startMinute: number
  endMinute: number
  unitMinutes: number
  amountMinor: number
  currency: string
}

export type ParkingLocation = {
  id: number
  name: string
	 street: string
	 streetFrom: string
	 streetTo: string
	 zoneType: 'WHITE' | 'BLUE' | 'RED' | 'EXTRA'
	 sourceDocument: string
	 verified: boolean
  description: string
  timeZone: string
  currency: string
  minDurationMinutes: number
  maxDurationMinutes: number
  maxTotalDurationMinutes: number
  extensionAllowed: boolean
  maxExtensionCount: number
  chargingStartMinute: number
  chargingEndMinute: number
  rateBands: RateBand[]
}

export type MapSegment = {
  start: { latitude: number; longitude: number }
  end: { latitude: number; longitude: number }
}

export type ActiveSession = {
  id: number
  parkingLocationId: number
  parkingLocationName: string
  streetRange: string
  timeZone: string
  licencePlate: string
  vehicleLabel: string
  startsAt: string
  expiresAt: string
  remainingSeconds: number
  extensionCount: number
  extensionAllowed: boolean
  extensionsRemaining: number
  minDurationMinutes: number
  maxDurationMinutes: number
}

export type PaymentOutcome = {
  merchantOrderId: string
  amountMinor: number
  currency: string
  status: string
  createdAt: string
}

export type HistoryEntry = {
  id: number
  parkingLocationName: string
  streetRange: string
  timeZone: string
  licencePlate: string
  vehicleLabel: string
  startsAt: string
  expiresAt: string
  status: string
  extensionCount: number
  payments: PaymentOutcome[]
}

export type ParkingOrder = {
  id: number
  amountMinor: number
  currency: string
  status: string
}
