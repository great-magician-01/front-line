import { useMemo } from 'react'
import { Link, useParams, useSearchParams } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { AlertTriangle, ArrowRight, Bookmark, CalendarDays, Link2 } from 'lucide-react'
import { api, ApiError, errorMessage } from '../lib/api'
import { useAuth } from '../context/AuthContext'
import {
  estimateReadingMinutes,
  formatClockTime,
  formatEditionHero,
  formatMonthDay,
  formatTime,
  formatYearMonth,
  isoWeekNumber,
  relativeEditionLabel,
  sectionAccentClass,
  sectionLabel,
} from '../lib/format'
import { getReadItemIds } from '../lib/reading'
import { contentStatusView, sectionStatusView, type Tone } from '../lib/status'
import { cx } from '../lib/cn'
import type { EditionDetail, Section, SectionKind } from '../lib/types'
import { Badge, EmptyState, ErrorState, PageLoader, StatusDot } from '../components/ui'
import { Markdown } from '../components/Markdown'

type Tab = 'all' | SectionKind

const tabs: Array<{ key: Tab; label: string }> = [
  { key: 'all', label: '全部' },
  { key: 'ai', label: 'AI' },
  { key: 'acg', label: 'ACG' },
  { key: 'follow_up', label: '关注追踪' },
]

function parseTab(value: string | null): Tab {
  if (value === 'ai' || value === 'acg' || value === 'follow_up') return value
  return 'all'
}

function SectionNotice({ section }: { section: Section }) {
  if (section.status === 'ready') return null
  const view = sectionStatusView(section.status)
  const failed = section.status === 'failed'
  return (
    <div
      className={cx(
        'mb-4 flex items-start gap-2.5 rounded-lg border px-3.5 py-3 text-[11px] leading-5',
        failed ? 'border-danger bg-dangerbg text-danger' : 'border-[#e3d3b4] bg-yellowbg text-yellow',
      )}
    >
      <AlertTriangle className="mt-0.5 h-4 w-4 flex-none" aria-hidden="true" />
      <div className="min-w-0 flex-1">
        <div className="flex flex-wrap items-center gap-2">
          <strong className="font-semibold">
            {sectionLabel(section.kind)} 分类本次{view.label}
          </strong>
          <Badge tone={view.tone}>{view.label}</Badge>
        </div>
        <p className="mt-1 break-words">
          {section.error_summary ||
            (failed ? '该分类本次生成失败，未展示旧内容。' : '该分类部分内容缺失，页面仅展示已确认的内容。')}
        </p>
      </div>
    </div>
  )
}

function SectionBrief({ section }: { section: Section }) {
  const view = sectionStatusView(section.status)
  if (!section.brief_markdown.trim() && section.status === 'ready') return null
  return (
    <section className="mb-3 rounded-[10px] border border-line bg-paper2 px-5 py-4">
      <div className="mb-2 flex flex-wrap items-center gap-2">
        <div className="text-[9px] font-bold tracking-[1.6px] text-accent">
          {sectionLabel(section.kind)} BRIEF / 分类简报
        </div>
        <Badge tone={view.tone}>{view.label}</Badge>
      </div>
      {section.status !== 'ready' ? <SectionNotice section={section} /> : null}
      {section.brief_markdown.trim() ? (
        <Markdown content={section.brief_markdown} className="brief-copy" />
      ) : section.status === 'ready' ? (
        <p className="text-[12px] leading-6 text-muted">本分类暂无简报文字，请直接阅读下方事件整理。</p>
      ) : null}
    </section>
  )
}

function statusLine(edition: EditionDetail): { text: string; tone: Tone } {
  const issue = '第 ' + edition.issue_number + ' 期'
  if (edition.content_status === 'complete') return { text: issue + ' · 今日新闻包已发布', tone: 'green' }
  if (edition.content_status === 'partial')
    return { text: issue + ' · 今日新闻包已发布 · 部分内容缺失', tone: 'yellow' }
  return { text: issue + ' · 今日新闻包已发布 · 分类生成失败', tone: 'danger' }
}

function readerCount(edition: EditionDetail, tab: Tab): number {
  if (tab === 'ai') return edition.ai_count
  if (tab === 'acg') return edition.acg_count
  if (tab === 'follow_up') return edition.follow_count
  return edition.item_count
}

export function ReaderPage() {
  const { date = '' } = useParams()
  const [searchParams, setSearchParams] = useSearchParams()
  const tab = parseTab(searchParams.get('tab'))
  const { timezone } = useAuth()

  const editionsQuery = useQuery({
    queryKey: ['editions', 'recent'],
    queryFn: ({ signal }) => api.editions(6, 0, signal),
  })
  const editionQuery = useQuery({
    queryKey: ['edition', date],
    queryFn: ({ signal }) => api.edition(date, signal),
    enabled: /^\d{4}-\d{2}-\d{2}$/.test(date),
  })

  const edition = editionQuery.data?.edition
  const entries = useMemo(() => {
    if (!edition) return []
    const all = edition.sections.flatMap((section) => section.items.map((item) => ({ item, section })))
    return tab === 'all' ? all : all.filter((entry) => entry.section.kind === tab)
  }, [edition, tab])

  const readSet = useMemo(() => new Set(edition ? getReadItemIds(edition.generation_id) : []), [edition])
  const readCount = useMemo(() => {
    if (!edition) return 0
    let count = 0
    for (const section of edition.sections) {
      for (const item of section.items) if (readSet.has(item.id)) count += 1
    }
    return count
  }, [edition, readSet])

  if (!/^\d{4}-\d{2}-\d{2}$/.test(date)) {
    return (
      <div className="mx-auto max-w-2xl px-5 py-16">
        <EmptyState title="日期格式无效" description="新闻包地址应类似 /editions/2026-12-26。" />
      </div>
    )
  }
  if (editionQuery.isPending) return <PageLoader label="正在载入今日新闻包…" />
  if (editionQuery.isError) {
    if (editionQuery.error instanceof ApiError && editionQuery.error.status === 404) {
      const latest = editionsQuery.data?.items[0]?.edition_date
      return (
        <div className="mx-auto max-w-2xl px-5 py-16">
          <EmptyState
            title="未找到这一期已发布的新闻包"
            description={'没有找到 ' + formatMonthDay(date) + ' 的已发布内容。草稿或未同步的版本不会出现在阅读器中。'}
            action={
              latest ? (
                <Link
                  to={'/editions/' + latest}
                  className="text-[12px] font-semibold text-accentdark underline underline-offset-4"
                >
                  阅读最近一期（{formatMonthDay(latest)}）
                </Link>
              ) : null
            }
          />
        </div>
      )
    }
    return (
      <div className="mx-auto max-w-2xl px-5 py-16">
        <ErrorState message={errorMessage(editionQuery.error)} onRetry={() => void editionQuery.refetch()} />
      </div>
    )
  }
  if (!edition) return null

  const status = statusLine(edition)
  const minutes = estimateReadingMinutes(edition)
  const totalItems = edition.item_count
  const pct = totalItems > 0 ? Math.min(100, Math.round((readCount / totalItems) * 100)) : 0
  const activeSection = tab === 'all' ? null : (edition.sections.find((section) => section.kind === tab) ?? null)
  const recentEditions = editionsQuery.data?.items.slice(0, 6) ?? [edition]
  const nonReadySections = edition.sections.filter((section) => section.status !== 'ready')

  const setTab = (next: Tab) => {
    const params = new URLSearchParams(searchParams)
    if (next === 'all') params.delete('tab')
    else params.set('tab', next)
    setSearchParams(params, { replace: true })
  }

  return (
    <div className="mx-auto grid max-w-[1390px] gap-7 px-5 py-8 sm:px-6 md:grid-cols-[150px_minmax(0,1fr)] md:gap-8 md:py-9 lg:grid-cols-[190px_minmax(0,1fr)_245px] lg:gap-11 lg:px-9 lg:py-[34px]">
      <aside className="hidden min-w-0 md:block">
        <div className="sticky top-[100px] lg:top-[104px]">
          <div className="mb-3.5 mt-1 text-[9px] font-bold tracking-[1.8px] text-faint">RECENT EDITIONS</div>
          <div className="grid gap-1">
            {recentEditions.map((item) => {
              const active = item.edition_date === date
              return (
                <Link
                  key={item.edition_date}
                  to={'/editions/' + item.edition_date}
                  className={cx(
                    'flex w-full items-center justify-between rounded-[7px] px-3 py-2.5 text-left text-[11px] transition-colors',
                    active ? 'bg-paper3 text-ink' : 'text-muted hover:bg-paper2 hover:text-ink',
                  )}
                >
                  <span>
                    <strong className={cx('block text-[12px]', active ? 'font-bold text-ink' : 'font-medium')}>
                      {formatMonthDay(item.edition_date)}
                    </strong>
                    <small className="mt-0.5 block text-[9px] text-faint">
                      {relativeEditionLabel(item.edition_date, timezone)}
                    </small>
                  </span>
                  <span className={cx('text-[9px]', active ? 'text-accent' : 'text-faint')}>{item.item_count}</span>
                </Link>
              )
            })}
          </div>
          <Link
            to="/archive"
            className="mt-3.5 flex items-center gap-1.5 px-3 py-2 text-[10px] text-muted transition-colors hover:text-accent"
          >
            <CalendarDays className="h-3.5 w-3.5" aria-hidden="true" /> 查看全部归档
          </Link>
          <div className="mt-7 border-t border-line px-3 pt-4 text-[9px] leading-[1.9] text-faint">
            <span className="mb-1.5 block text-green">
              <StatusDot tone="green" className="mr-1.5 align-middle" />
              内容由本地 Foundation 生成并同步
            </span>
            正文原料与搜索记录只保存在你的 NAS。云端仅保存阅读所需的 AI 整理与来源索引。
          </div>
        </div>
      </aside>

      <main className="min-w-0">
        <div
          className="mb-3.5 flex flex-wrap items-center gap-2 text-[10px] font-semibold"
          style={{ color: 'var(--' + status.tone + ')' }}
        >
          <StatusDot tone={status.tone} />
          <span>{status.text}</span>
          {edition.content_status !== 'complete' ? (
            <Badge tone={contentStatusView(edition.content_status).tone}>
              {contentStatusView(edition.content_status).label}
            </Badge>
          ) : null}
        </div>
        <h1 className="mb-2 font-serif text-[30px] font-medium leading-[1.2] tracking-[-0.5px] text-ink sm:text-[35px]">
          {formatEditionHero(date)}
        </h1>
        <div className="mb-5 text-[11px] text-muted sm:mb-6">
          {date.slice(0, 4)} 年 · 第 {isoWeekNumber(date)} 周 · {edition.item_count} 条新闻 · 预计阅读 {minutes} 分钟
        </div>

        <section className="mb-[22px] border-y border-line border-t-ink py-5 sm:py-[22px]">
          <div className="mb-2 text-[9px] font-bold tracking-[1.7px] text-accent">THE DAILY BRIEF / 今日简报</div>
          <h2 className="mb-2.5 max-w-3xl font-serif text-[22px] font-semibold leading-[1.5] tracking-[-0.3px] text-ink sm:text-[24px]">
            {edition.lead_title || '今日简报'}
          </h2>
          <p className="max-w-[690px] text-[12px] leading-[1.9] text-[#59615f]">
            {edition.lead_summary || '本期暂无简短摘要，请查看各分类内容与事件详细整理。'}
          </p>
          <div className="mt-4 flex flex-wrap gap-x-5 gap-y-1.5 text-[10px] text-faint">
            <span>
              <strong className="mr-1 text-[11px] text-ink">{edition.ai_count}</strong>AI 新闻
            </span>
            <span>
              <strong className="mr-1 text-[11px] text-ink">{edition.acg_count}</strong>ACG 动态
            </span>
            <span>
              <strong className="mr-1 text-[11px] text-ink">{edition.follow_count}</strong>关注追踪
            </span>
            <span>
              <strong className="mr-1 text-[11px] text-ink">{edition.source_count}</strong>来源
            </span>
          </div>
        </section>

        <div
          className="-mx-1 mb-1 flex items-center gap-0.5 overflow-x-auto border-b border-line px-1 hide-scrollbar"
          role="tablist"
          aria-label="分类筛选"
        >
          {tabs.map((item) => {
            const active = tab === item.key
            const count = readerCount(edition, item.key)
            return (
              <button
                key={item.key}
                type="button"
                role="tab"
                aria-selected={active}
                onClick={() => setTab(item.key)}
                className={cx(
                  'relative whitespace-nowrap px-3 py-2.5 text-[11px] transition-colors sm:px-3.5',
                  active ? 'font-bold text-ink' : 'text-muted hover:text-ink',
                )}
              >
                {item.label}
                <span className="ml-1 text-[9px] text-faint">{count}</span>
                {active ? <span className="absolute inset-x-2 bottom-0 h-[2px] bg-ink" /> : null}
              </button>
            )
          })}
        </div>

        {tab === 'all' && nonReadySections.length > 0 ? (
          <div className="mt-4">
            {nonReadySections.map((section) => (
              <SectionNotice key={section.id} section={section} />
            ))}
          </div>
        ) : null}

        {tab !== 'all' ? (
          activeSection ? (
            <div className="mt-4">
              <SectionBrief section={activeSection} />
            </div>
          ) : (
            <div className="mt-4">
              <EmptyState
                title={'本期没有' + sectionLabel(tab) + '分类'}
                description="Foundation 本次没有生成该分类内容，请查看其他分类或稍后重试。"
                className="bg-paper"
              />
            </div>
          )
        ) : null}

        {entries.length === 0 ? (
          tab !== 'all' && activeSection?.status === 'failed' ? (
            <div className="mt-4">
              <EmptyState
                title="该分类本次生成失败"
                description="为避免把旧内容冒充为今天的结果，这里不会显示替代新闻。"
                className="bg-paper"
              />
            </div>
          ) : (
            <div className="mt-4">
              <EmptyState
                title="暂无新闻事件"
                description="本期这个范围内没有可展示的已发布事件。"
                className="bg-paper"
              />
            </div>
          )
        ) : (
          <div className="grid">
            {entries.map((entry, index) => {
              const { item, section } = entry
              const sites = item.sources
                .map((source) => source.site_name)
                .filter(Boolean)
                .filter((site, idx, arr) => arr.indexOf(site) === idx)
                .slice(0, 2)
                .join('、')
              const metaSecond = forMetaSecond(section.kind, item.importance)
              return (
                <article
                  key={item.id}
                  id={'story-' + item.id}
                  className="grid scroll-mt-24 grid-cols-[30px_minmax(0,1fr)] gap-2.5 border-b border-line py-5 sm:grid-cols-[34px_minmax(0,1fr)] sm:gap-3"
                >
                  <div className="pt-0.5 font-serif text-[16px] italic text-[#aaa79f]">
                    {String(index + 1).padStart(2, '0')}
                  </div>
                  <div className="min-w-0">
                    <div className="mb-1.5 flex flex-wrap items-center gap-x-1.5 gap-y-0.5 text-[10px] text-muted">
                      <span className={cx('font-semibold tracking-[0.3px]', sectionAccentClass(section.kind))}>
                        {sectionLabel(section.kind)}
                      </span>
                      <span className="text-faint">/</span>
                      <span>{metaSecond}</span>
                    </div>
                    <Link
                      to={'/editions/' + date + '/items/' + item.id + (tab === 'all' ? '' : '?tab=' + tab)}
                      className="group flex items-start justify-between gap-3 font-serif text-[18px] font-semibold leading-[1.55] text-ink transition-colors hover:text-accentdark sm:text-[19px]"
                    >
                      <span>{item.title}</span>
                      <ArrowRight
                        className="mt-1.5 h-4 w-4 flex-none text-faint transition-transform group-hover:translate-x-0.5 group-hover:text-accent"
                        aria-hidden="true"
                      />
                    </Link>
                    {item.summary ? (
                      <p className="mb-2 mt-1.5 max-w-[660px] text-[12px] leading-[1.8] text-muted">{item.summary}</p>
                    ) : null}
                    <div className="flex flex-wrap items-center gap-x-1.5 gap-y-0.5 text-[10px] text-faint">
                      {section.kind === 'follow_up' ? (
                        <Bookmark className="h-3 w-3 flex-none" aria-hidden="true" />
                      ) : (
                        <Link2 className="h-3 w-3 flex-none" aria-hidden="true" />
                      )}
                      <span>{item.sources.length} 个来源</span>
                      {sites ? (
                        <>
                          <span>·</span>
                          <span>{sites}</span>
                        </>
                      ) : null}
                      {item.published_at ? (
                        <>
                          <span>·</span>
                          <span>来源时间 {formatClockTime(item.published_at, timezone)}</span>
                        </>
                      ) : null}
                    </div>
                  </div>
                </article>
              )
            })}
          </div>
        )}
      </main>

      <aside className="hidden min-w-0 lg:block">
        <div className="sticky top-[104px]">
          <div className="mb-5 border-b border-line pb-5">
            <h3 className="mb-3.5 flex items-center justify-between text-[11px] font-bold text-ink">
              阅读目录
              <span className="text-[9px] font-normal text-faint">{tab === 'all' ? 'ISSUE' : sectionLabel(tab)}</span>
            </h3>
            {entries.length > 0 ? (
              <div className="grid max-h-[70vh] gap-2.5 overflow-y-auto pr-1">
                {entries.map((entry, index) => (
                  <a
                    key={entry.item.id}
                    href={'#story-' + entry.item.id}
                    className="flex gap-2 text-[11px] leading-[1.55] text-muted transition-colors hover:text-accent"
                  >
                    <span className="font-serif text-faint">{String(index + 1).padStart(2, '0')}</span>
                    <span className="line-clamp-2">{entry.item.title}</span>
                  </a>
                ))}
              </div>
            ) : (
              <p className="text-[10px] leading-5 text-faint">当前分类暂无目录条目。</p>
            )}
          </div>

          <div className="mb-5 border-b border-line pb-5">
            <h3 className="mb-3.5 text-[11px] font-bold text-ink">本期阅读</h3>
            <div className="flex items-center gap-3">
              <div
                className="grid h-12 w-12 flex-none place-items-center rounded-full"
                style={{ background: 'conic-gradient(var(--accent) ' + pct + '%, #e4e1d9 0)' }}
                aria-hidden="true"
              >
                <span className="grid h-9 w-9 place-items-center rounded-full bg-paper text-[9px] font-bold text-ink">
                  {pct}%
                </span>
              </div>
              <div className="text-[11px] leading-5 text-muted">
                <strong className="mb-0.5 block text-[12px] text-ink">
                  {readCount} / {totalItems} 条已读
                </strong>
                从一条感兴趣的内容开始即可
              </div>
            </div>
          </div>

          <div className="mb-5 border-b border-line pb-5">
            <h3 className="mb-3.5 text-[11px] font-bold text-ink">本期信息</h3>
            <dl className="grid gap-1.5 text-[10px] leading-5 text-faint">
              <div className="flex justify-between gap-3">
                <dt>同步时间</dt>
                <dd className="text-muted">
                  {formatTime(edition.published_at ?? edition.created_at, timezone) || '—'}
                </dd>
              </div>
              <div className="flex justify-between gap-3">
                <dt>来源数量</dt>
                <dd className="text-muted">{edition.source_count} 个</dd>
              </div>
              <div className="flex justify-between gap-3">
                <dt>内容结构</dt>
                <dd className="text-muted">v{edition.schema_version}</dd>
              </div>
              <div className="flex justify-between gap-3">
                <dt>同步状态</dt>
                <dd className="text-muted">{contentStatusView(edition.content_status).label}</dd>
              </div>
              <div className="flex justify-between gap-3">
                <dt>版本日期</dt>
                <dd className="text-muted">{formatYearMonth(date)}</dd>
              </div>
            </dl>
          </div>
        </div>
      </aside>
    </div>
  )
}

function forMetaSecond(kind: SectionKind, importance: number): string {
  if (kind === 'follow_up') return '来自你的划词关注'
  if (importance >= 8) return '今日重点'
  return '事件整理'
}
