import type { EditionDetail, EditionSummary, SectionKind } from './types'

// Date-only values (YYYY-MM-DD) are calendar dates, so they are formatted explicitly in UTC
// to avoid any browser-local timezone shift. Timestamp fields always use the configured timezone.
const DATE_ONLY_TZ = 'UTC'

export function parseEditionDate(date: string): Date {
  const parts = date.split('-').map(Number)
  return new Date(Date.UTC(parts[0], parts[1] - 1, parts[2]))
}

export function todayInTimezone(timeZone: string, now = new Date()): string {
  const parts = new Intl.DateTimeFormat('en-US', {
    timeZone,
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
  }).formatToParts(now)
  const values: Record<string, string> = {}
  for (const part of parts) {
    if (part.type !== 'literal') values[part.type] = part.value
  }
  return values.year + '-' + values.month + '-' + values.day
}

export function previousDate(date: string): string {
  const d = parseEditionDate(date)
  d.setUTCDate(d.getUTCDate() - 1)
  return d.toISOString().slice(0, 10)
}

export function formatMonthDay(date: string): string {
  return new Intl.DateTimeFormat('zh-CN', {
    timeZone: DATE_ONLY_TZ,
    month: 'long',
    day: 'numeric',
  }).format(parseEditionDate(date))
}

export function formatWeekday(date: string): string {
  return new Intl.DateTimeFormat('zh-CN', { timeZone: DATE_ONLY_TZ, weekday: 'long' }).format(parseEditionDate(date))
}

export function formatWeekdayShort(date: string): string {
  return new Intl.DateTimeFormat('zh-CN', { timeZone: DATE_ONLY_TZ, weekday: 'short' }).format(parseEditionDate(date))
}

export function formatEditionHero(date: string): string {
  return formatMonthDay(date) + '，' + formatWeekday(date)
}

export function formatFullDate(date: string): string {
  return new Intl.DateTimeFormat('zh-CN', {
    timeZone: DATE_ONLY_TZ,
    year: 'numeric',
    month: 'long',
    day: 'numeric',
  }).format(parseEditionDate(date))
}

export function formatYearMonth(date: string): string {
  return new Intl.DateTimeFormat('zh-CN', {
    timeZone: DATE_ONLY_TZ,
    year: 'numeric',
    month: 'long',
  }).format(parseEditionDate(date))
}

export function isoWeekNumber(date: string): number {
  const d = parseEditionDate(date)
  const day = d.getUTCDay() || 7
  d.setUTCDate(d.getUTCDate() + 4 - day)
  const yearStart = Date.UTC(d.getUTCFullYear(), 0, 1)
  return Math.ceil(((d.getTime() - yearStart) / 86400000 + 1) / 7)
}

export function relativeEditionLabel(date: string, timeZone: string, now = new Date()): string {
  const today = todayInTimezone(timeZone, now)
  const weekday = formatWeekdayShort(date)
  if (date === today) return '今天 · ' + weekday
  if (date === previousDate(today)) return '昨天 · ' + weekday
  return weekday
}

function validDate(iso: string | null | undefined): Date | null {
  if (!iso) return null
  const d = new Date(iso)
  return Number.isNaN(d.getTime()) ? null : d
}

export function formatTime(iso: string | null | undefined, timeZone: string): string {
  const d = validDate(iso)
  if (!d) return ''
  return new Intl.DateTimeFormat('zh-CN', {
    timeZone,
    hour: '2-digit',
    minute: '2-digit',
    hourCycle: 'h23',
  }).format(d)
}

export function formatDateTime(iso: string | null | undefined, timeZone: string): string {
  const d = validDate(iso)
  if (!d) return ''
  return new Intl.DateTimeFormat('zh-CN', {
    timeZone,
    year: 'numeric',
    month: 'long',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
    hourCycle: 'h23',
  }).format(d)
}

export function formatTimestampDate(iso: string | null | undefined, timeZone: string): string {
  const d = validDate(iso)
  if (!d) return ''
  return new Intl.DateTimeFormat('zh-CN', {
    timeZone,
    year: 'numeric',
    month: 'long',
    day: 'numeric',
  }).format(d)
}

export function formatClockTime(iso: string | null | undefined, timeZone: string): string {
  const d = validDate(iso)
  if (!d) return ''
  return new Intl.DateTimeFormat('zh-CN', {
    timeZone,
    month: 'long',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
    hourCycle: 'h23',
  }).format(d)
}

export function charCount(text: string): number {
  return [...text].length
}

export function estimateReadingMinutes(edition: Pick<EditionDetail, 'sections' | 'lead_summary'>): number {
  let chars = charCount(edition.lead_summary || '')
  for (const section of edition.sections) {
    chars += charCount(section.brief_markdown || '')
    for (const item of section.items) {
      chars += charCount(item.summary || '') + charCount(item.detail_markdown || '')
    }
  }
  if (chars === 0) return 1
  return Math.max(1, Math.ceil(chars / 400))
}

export function sectionLabel(kind: SectionKind | string): string {
  if (kind === 'ai') return 'AI'
  if (kind === 'acg') return 'ACG'
  if (kind === 'follow_up') return '关注追踪'
  return kind
}

export function sectionAccentClass(kind: SectionKind | string): string {
  if (kind === 'acg') return 'text-purple'
  if (kind === 'follow_up') return 'text-green'
  return 'text-accent'
}

export function truncateText(text: string, max: number): string {
  const chars = [...text]
  if (chars.length <= max) return text
  return chars.slice(0, Math.max(1, max - 1)).join('') + '…'
}

export function versionLabel(generationId: string): string {
  return generationId.length > 10 ? generationId.slice(0, 8) : generationId
}

export function initials(username: string): string {
  const trimmed = username.trim()
  if (!trimmed) return 'FL'
  return trimmed.slice(0, 2).toUpperCase()
}

export function isToday(date: string, timeZone: string, now = new Date()): boolean {
  return date === todayInTimezone(timeZone, now)
}

export function monthKey(date: string): string {
  return date.slice(0, 7)
}

export function buildArchiveTitle(edition: EditionSummary): string {
  return edition.lead_title || '今日简报'
}

export function formatTodayLabel(date: string, timeZone: string, now = new Date()): string {
  const today = todayInTimezone(timeZone, now)
  const weekday = formatWeekdayShort(date)
  if (date === today) return '今天 · ' + weekday
  if (date === previousDate(today)) return '昨天 · ' + weekday
  return formatWeekday(date)
}
