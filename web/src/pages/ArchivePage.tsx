import { Link } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { errorMessage, fetchAllEditions } from '../lib/api'
import { buildArchiveTitle, formatWeekday, formatYearMonth, monthKey, parseEditionDate } from '../lib/format'
import { contentStatusView } from '../lib/status'
import type { EditionSummary } from '../lib/types'
import { Badge, EmptyState, ErrorState, PageLoader } from '../components/ui'

interface MonthGroup {
  key: string
  label: string
  items: EditionSummary[]
}

function groupByMonth(items: EditionSummary[]): MonthGroup[] {
  const groups: MonthGroup[] = []
  for (const item of items) {
    const key = monthKey(item.edition_date)
    const last = groups[groups.length - 1]
    if (last && last.key === key) last.items.push(item)
    else groups.push({ key, label: formatYearMonth(item.edition_date), items: [item] })
  }
  return groups
}

export function ArchivePage() {
  const editionsQuery = useQuery({ queryKey: ['editions'], queryFn: ({ signal }) => fetchAllEditions(signal) })

  if (editionsQuery.isPending) return <PageLoader label="正在整理历史归档…" />
  if (editionsQuery.isError) {
    return (
      <div className="mx-auto max-w-2xl px-5 py-16">
        <ErrorState message={errorMessage(editionsQuery.error)} onRetry={() => void editionsQuery.refetch()} />
      </div>
    )
  }
  const items = editionsQuery.data?.items ?? []
  const groups = groupByMonth(items)

  return (
    <div className="mx-auto grid max-w-[1180px] gap-7 px-5 py-8 sm:px-6 md:grid-cols-[150px_minmax(0,1fr)] md:gap-8 md:py-9 lg:grid-cols-[190px_minmax(0,1fr)] lg:gap-11 lg:px-9 lg:py-[34px]">
      <aside className="hidden min-w-0 md:block">
        <div className="sticky top-[100px] lg:top-[104px]">
          <div className="mb-3.5 mt-1 text-[9px] font-bold tracking-[1.8px] text-faint">THE ARCHIVE</div>
          <p className="px-2 text-[11px] leading-[1.9] text-muted">
            每一期都保留当时的发布版本，旧划词和来源引用不会随后续补跑而丢失。补跑会生成新的版本，并在归档中成为当天的最新一期。
          </p>
        </div>
      </aside>

      <main className="mx-auto w-full min-w-0 max-w-[900px]">
        <header className="mb-6 border-b border-line pb-5">
          <div className="mb-1.5 text-[10px] font-bold tracking-[1.7px] text-accent">PAST EDITIONS</div>
          <h1 className="font-serif text-[30px] font-medium leading-tight text-ink sm:text-[32px]">新闻归档</h1>
          <p className="mt-2 text-[12px] leading-6 text-muted">按日期回看每日简报、详细内容与当时的关注结果。</p>
        </header>

        {items.length === 0 ? (
          <EmptyState
            title="归档还是空的"
            description="当 Foundation 完成第一次同步并发布后，每一天的新闻包都会保留在这里。"
          />
        ) : (
          groups.map((group) => (
            <section key={group.key}>
              <h2 className="mb-2 mt-6 font-serif text-[20px] font-medium text-ink">{group.label}</h2>
              {group.items.map((item) => {
                const view = contentStatusView(item.content_status)
                const day = parseEditionDate(item.edition_date).getUTCDate()
                const subParts = [
                  item.item_count + ' 条新闻',
                  item.follow_count + ' 条关注追踪',
                  item.source_count + ' 个来源',
                ]
                if (item.content_status === 'partial') subParts.push('部分内容缺失')
                if (item.content_status === 'failed') subParts.push('生成失败')
                return (
                  <Link
                    key={item.edition_date}
                    to={'/editions/' + item.edition_date}
                    className="grid grid-cols-[56px_minmax(0,1fr)] items-center gap-4 border-b border-line py-[18px] transition-colors hover:text-accentdark sm:grid-cols-[80px_minmax(0,1fr)_auto] sm:gap-[18px]"
                  >
                    <div className="font-serif text-[26px] leading-none text-ink">
                      {String(day).padStart(2, '0')}
                      <small className="mt-1.5 block font-sans text-[8px] tracking-[1px] text-faint">
                        {formatWeekday(item.edition_date)}
                      </small>
                    </div>
                    <div className="min-w-0">
                      <div className="mb-1 font-serif text-[16px] font-semibold leading-[1.55] text-ink">
                        {buildArchiveTitle(item)}
                      </div>
                      <div className="text-[10px] leading-5 text-muted">{subParts.join(' · ')}</div>
                    </div>
                    <Badge tone={view.tone} className="hidden sm:inline-flex">
                      {view.label}
                    </Badge>
                  </Link>
                )
              })}
            </section>
          ))
        )}
        {items.length > 0 ? (
          <p className="mt-6 text-[10px] leading-5 text-faint">
            共 {editionsQuery.data?.total ?? items.length}{' '}
            期已发布新闻包。显示日期时使用配置时区，不依赖浏览器本地时区。
          </p>
        ) : null}
      </main>
    </div>
  )
}
