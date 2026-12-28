import {
  estimateReadingMinutes,
  formatClockTime,
  formatEditionHero,
  formatTime,
  formatTodayLabel,
  isoWeekNumber,
  relativeEditionLabel,
  todayInTimezone,
} from './format'
import type { EditionDetail } from './types'

describe('format utilities', () => {
  it('formats date-only values without browser-local timezone drift', () => {
    expect(formatEditionHero('2026-12-26')).toBe('12月26日，星期六')
    expect(formatEditionHero('2026-01-01')).toBe('1月1日，星期四')
    expect(isoWeekNumber('2026-12-26')).toBe(52)
  })

  it('computes today in the configured timezone', () => {
    const instant = new Date('2026-12-26T17:30:00Z')
    expect(todayInTimezone('Asia/Shanghai', instant)).toBe('2026-12-27')
    expect(todayInTimezone('America/Los_Angeles', instant)).toBe('2026-12-26')
    expect(todayInTimezone('UTC', instant)).toBe('2026-12-26')
  })

  it('formats timestamps explicitly in the configured timezone', () => {
    const iso = '2026-12-26T23:30:00Z'
    expect(formatTime(iso, 'Asia/Shanghai')).toBe('07:30')
    expect(formatTime(iso, 'America/Los_Angeles')).toBe('15:30')
    expect(formatClockTime(iso, 'Asia/Shanghai')).toBe('12月27日 07:30')
    expect(formatTime('', 'Asia/Shanghai')).toBe('')
    expect(formatTime('not-a-date', 'Asia/Shanghai')).toBe('')
  })

  it('labels editions relative to today in the configured timezone', () => {
    const now = new Date('2026-12-26T17:30:00Z') // 2026-12-27 01:30 in Shanghai
    expect(relativeEditionLabel('2026-12-27', 'Asia/Shanghai', now)).toBe('今天 · 周日')
    expect(relativeEditionLabel('2026-12-26', 'Asia/Shanghai', now)).toBe('昨天 · 周六')
    expect(relativeEditionLabel('2026-12-20', 'Asia/Shanghai', now)).toBe('周日')
  })

  it('estimates reading time from edition content', () => {
    const detail = {
      lead_summary: '摘要',
      sections: [{ brief_markdown: '简报', items: [{ summary: '摘要', detail_markdown: '详细内容' }] }],
    } as unknown as EditionDetail
    expect(estimateReadingMinutes(detail)).toBeGreaterThanOrEqual(1)
    expect(formatTodayLabel('2026-12-27', 'Asia/Shanghai', new Date('2026-12-26T17:30:00Z'))).toBe('今天 · 周日')
  })
})
