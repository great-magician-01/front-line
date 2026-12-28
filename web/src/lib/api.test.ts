import { afterEach, describe, expect, it, vi } from 'vitest'
import { fetchAllEditions, fetchAllFollowUps } from './api'
import type { EditionSummary, FollowUpSummary } from './types'

function editionItem(i: number): EditionSummary {
  return {
    edition_date: '2026-01-' + String((i % 28) + 1).padStart(2, '0'),
    generation_id: 'gen-' + i,
    status: 'published',
    content_status: 'complete',
    schema_version: 1,
    published_at: null,
    created_at: '2026-01-01T00:00:00Z',
    lead_title: 't' + i,
    lead_summary: '',
    item_count: 1,
    ai_count: 1,
    acg_count: 0,
    follow_count: 0,
    source_count: 1,
    issue_number: i + 1,
  }
}

function followItem(i: number): FollowUpSummary {
  return {
    id: '00000000-0000-4000-8000-' + String(i).padStart(12, '0'),
    document_version_id: 'gen-1',
    item_id: '00000000-0000-4000-9000-' + String(i).padStart(12, '0'),
    item_title: 'item ' + i,
    edition_date: '2026-01-01',
    selected_text: 'text',
    prefix: '',
    suffix: '',
    start_offset: 0,
    end_offset: 4,
    note: '',
    mode: 'once',
    status: 'pending',
    client_request_id: 'req-' + i,
    retry_requested: false,
    last_checked_at: null,
    created_at: '2026-01-01T00:00:00Z',
    updated_at: '2026-01-01T00:00:00Z',
    run_count: 0,
    result_count: 0,
  }
}

function jsonResponse(body: unknown): Response {
  return {
    ok: true,
    status: 200,
    text: async () => JSON.stringify(body),
  } as Response
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('paged loaders', () => {
  it('fetchAllEditions fetches all pages with offset until total', async () => {
    const all = Array.from({ length: 450 }, (_, i) => editionItem(i))
    const offsets: number[] = []
    const fetchMock = vi.fn(async (input: unknown) => {
      const u = new URL(String(input), 'http://localhost')
      const offset = Number(u.searchParams.get('offset') ?? '0')
      offsets.push(offset)
      return jsonResponse({ items: all.slice(offset, offset + 200), total: all.length })
    })
    vi.stubGlobal('fetch', fetchMock)

    const res = await fetchAllEditions()
    expect(res.items).toHaveLength(450)
    expect(res.total).toBe(450)
    expect(offsets).toEqual([0, 200, 400])
  })

  it('fetchAllEditions stops when a later page returns empty despite stale total', async () => {
    const firstTen = Array.from({ length: 10 }, (_, i) => editionItem(i))
    let calls = 0
    const fetchMock = vi.fn(async () => {
      calls += 1
      return jsonResponse({ items: calls === 1 ? firstTen : [], total: 999 })
    })
    vi.stubGlobal('fetch', fetchMock)
    const res = await fetchAllEditions()
    expect(res.items).toHaveLength(10)
    expect(fetchMock).toHaveBeenCalledTimes(2)
  })

  it('fetchAllFollowUps loads beyond 200 items and preserves server stats', async () => {
    const all = Array.from({ length: 205 }, (_, i) => followItem(i))
    const offsets: number[] = []
    const stats = {
      total: 205,
      continuous_active: 0,
      once_pending: 205,
      today_updates: 0,
      failed_once: 0,
    }
    const fetchMock = vi.fn(async (input: unknown) => {
      const u = new URL(String(input), 'http://localhost')
      const offset = Number(u.searchParams.get('offset') ?? '0')
      offsets.push(offset)
      return jsonResponse({ items: all.slice(offset, offset + 200), stats })
    })
    vi.stubGlobal('fetch', fetchMock)

    const res = await fetchAllFollowUps()
    expect(res.items).toHaveLength(205)
    expect(res.stats.total).toBe(205)
    expect(offsets).toEqual([0, 200])
  })
})
