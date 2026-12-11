import type { ParkingLocation } from './api/types'

const cyrillicToLatin: Record<string, string> = {
  а: 'a', б: 'b', в: 'v', г: 'g', д: 'd', ђ: 'dj', е: 'e', ж: 'z', з: 'z', и: 'i', ј: 'j', к: 'k', л: 'l', љ: 'lj',
  м: 'm', н: 'n', њ: 'nj', о: 'o', п: 'p', р: 'r', с: 's', т: 't', ћ: 'c', у: 'u', ф: 'f', х: 'h', ц: 'c', ч: 'c',
  џ: 'dz', ш: 's',
}

// Makes "Булевар ослобођења", "Bulevar oslobođenja" and "bulevar oslobodjenja" equal.
export function normalizeSearchText(text: string): string {
  const latin = Array.from(text.toLowerCase())
    .map((character) => cyrillicToLatin[character] ?? character)
    .join('')
  return latin
    .replace(/đ/g, 'dj')
    .normalize('NFD')
    .replace(/[̀-ͯ]/g, '')
    .replace(/[^a-z0-9 ]/g, ' ')
    .replace(/\s+/g, ' ')
    .trim()
}

// A query with a house number is an address, which is looked up on the server.
export function looksLikeAddress(query: string): boolean {
  return /\d/.test(query)
}

// Sections whose name contains every word of the query, for example "kralja petra" or "Дунавска".
export function findStreetMatches(locations: ParkingLocation[], query: string, limit: number): ParkingLocation[] {
  const queryWords = normalizeSearchText(query).split(' ').filter((word) => word !== '')
  if (queryWords.length === 0) return []

  const matches: ParkingLocation[] = []
  for (const location of locations) {
    const searchableText = normalizeSearchText(`${location.name} ${location.street}`)
    if (queryWords.every((word) => searchableText.includes(word))) {
      matches.push(location)
    }
    if (matches.length === limit) break
  }
  return matches
}
