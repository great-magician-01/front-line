const PREFIX = 'fl_read:'

export function readStorageKey(generationId: string): string {
  return PREFIX + generationId
}

export function getReadItemIds(generationId: string): string[] {
  try {
    const raw = window.localStorage.getItem(readStorageKey(generationId))
    if (!raw) return []
    const parsed: unknown = JSON.parse(raw)
    if (!Array.isArray(parsed)) return []
    return parsed.filter((v): v is string => typeof v === 'string')
  } catch {
    return []
  }
}

export function markItemRead(generationId: string, itemId: string): void {
  try {
    const current = new Set(getReadItemIds(generationId))
    if (current.has(itemId)) return
    current.add(itemId)
    window.localStorage.setItem(readStorageKey(generationId), JSON.stringify([...current]))
  } catch {
    // Local reading progress is optional; storage failures must not break reading.
  }
}
