import { useEffect, useMemo, useRef, useState } from 'react'
import { Link, useLocation, useParams } from 'react-router-dom'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { ArrowLeft, Bookmark, Sparkles } from 'lucide-react'
import { api, ApiError, errorMessage, fetchAllFollowUps } from '../lib/api'
import { useAuth } from '../context/AuthContext'
import { useToast } from '../context/ToastContext'
import { applyFollowHighlights, captureWindowSelection, type SelectionAnchor } from '../lib/anchor'
import { charCount, formatMonthDay, sectionAccentClass, sectionLabel, truncateText } from '../lib/format'
import { useMediaQuery } from '../lib/hooks'
import { markItemRead } from '../lib/reading'
import { followStatusView } from '../lib/status'
import { cx } from '../lib/cn'
import type { CreateFollowUpPayload, FollowMode } from '../lib/types'
import { Badge, EmptyState, ErrorState, PageLoader } from '../components/ui'
import { Markdown } from '../components/Markdown'
import { FollowSelectionCard } from '../components/FollowSelectionCard'
import { SourceList } from '../components/SourceList'

function newRequestId(): string {
  if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') return crypto.randomUUID()
  return 'req-' + Date.now().toString(36) + '-' + Math.random().toString(36).slice(2, 10)
}

export function ArticlePage() {
  const { date = '', itemId = '' } = useParams()
  const location = useLocation()
  const { timezone } = useAuth()
  const { showToast } = useToast()
  const queryClient = useQueryClient()
  const isDesktop = useMediaQuery('(min-width: 1024px)')
  const tabParam = new URLSearchParams(location.search).get('tab')
  const backTo =
    '/editions/' +
    date +
    (tabParam === 'ai' || tabParam === 'acg' || tabParam === 'follow_up' ? '?tab=' + tabParam : '')

  const editionQuery = useQuery({
    queryKey: ['edition', date],
    queryFn: ({ signal }) => api.edition(date, signal),
    enabled: /^\d{4}-\d{2}-\d{2}$/.test(date),
  })
  const followUpsQuery = useQuery({
    queryKey: ['follow-ups'],
    queryFn: ({ signal }) => fetchAllFollowUps(signal),
    enabled: Boolean(editionQuery.data?.edition),
  })
  const edition = editionQuery.data?.edition

  const entries = useMemo(() => {
    if (!edition) return []
    return edition.sections.flatMap((section) => section.items.map((item) => ({ item, section })))
  }, [edition])
  const found = useMemo(() => entries.find((entry) => entry.item.id === itemId), [entries, itemId])

  const bodyRef = useRef<HTMLDivElement>(null)
  const selectionTimer = useRef<number | null>(null)
  const [anchor, setAnchor] = useState<SelectionAnchor | null>(null)
  const [requestId, setRequestId] = useState('')
  const [selectionWarning, setSelectionWarning] = useState('')

  useEffect(() => {
    if (edition && edition.sections.some((section) => section.items.some((item) => item.id === itemId))) {
      markItemRead(edition.generation_id, itemId)
    }
  }, [edition, itemId])

  useEffect(() => {
    const schedule = () => {
      if (selectionTimer.current !== null) window.clearTimeout(selectionTimer.current)
      selectionTimer.current = window.setTimeout(() => {
        const container = bodyRef.current
        if (!container) return
        const captured = captureWindowSelection(container)
        if (!captured) return
        if (charCount(captured.selected_text) > 2000) {
          setSelectionWarning('选中的文字过长，请控制在 2000 字以内。')
          return
        }
        setSelectionWarning('')
        setAnchor(captured)
        setRequestId(newRequestId())
      }, 160)
    }
    document.addEventListener('mouseup', schedule)
    document.addEventListener('keyup', schedule)
    document.addEventListener('touchend', schedule)
    document.addEventListener('selectionchange', schedule)
    return () => {
      document.removeEventListener('mouseup', schedule)
      document.removeEventListener('keyup', schedule)
      document.removeEventListener('touchend', schedule)
      document.removeEventListener('selectionchange', schedule)
      if (selectionTimer.current !== null) window.clearTimeout(selectionTimer.current)
    }
  }, [])

  const itemFollows = useMemo(() => {
    if (!edition) return []
    return (followUpsQuery.data?.items ?? []).filter(
      (follow) => follow.document_version_id === edition.generation_id && follow.item_id === itemId,
    )
  }, [followUpsQuery.data, edition, itemId])

  useEffect(() => {
    const container = bodyRef.current
    if (!container) return
    return applyFollowHighlights(
      container,
      itemFollows.map((follow) => ({
        start_offset: follow.start_offset,
        end_offset: follow.end_offset,
        selected_text: follow.selected_text,
      })),
    )
  }, [itemFollows, itemId, edition?.generation_id])

  const createFollow = useMutation({
    mutationFn: (payload: CreateFollowUpPayload) => api.createFollowUp(payload),
    onSuccess: (data, variables) => {
      showToast(variables.mode === 'once' ? '已保存：次日了解一次' : '已保存：持续关注')
      void queryClient.invalidateQueries({ queryKey: ['follow-ups'] })
      void queryClient.invalidateQueries({ queryKey: ['follow-up', data.follow_up.id] })
      setAnchor(null)
      setRequestId('')
      window.getSelection()?.removeAllRanges()
    },
    onError: (error) => showToast(errorMessage(error), 'error'),
  })

  const clearSelection = () => {
    setAnchor(null)
    setRequestId('')
    window.getSelection()?.removeAllRanges()
  }

  const saveFollow = (mode: FollowMode, note: string) => {
    if (!edition || !found || !anchor) return
    createFollow.mutate({
      document_version_id: edition.generation_id,
      item_id: found.item.id,
      selected_text: anchor.selected_text,
      prefix: anchor.prefix,
      suffix: anchor.suffix,
      start_offset: anchor.start_offset,
      end_offset: anchor.end_offset,
      note,
      mode,
      client_request_id: requestId || newRequestId(),
    })
  }

  if (!/^\d{4}-\d{2}-\d{2}$/.test(date) || !itemId) {
    return (
      <div className="mx-auto max-w-2xl px-5 py-16">
        <EmptyState title="文章地址无效" description="请返回新闻包重新选择一条事件。" />
      </div>
    )
  }
  if (editionQuery.isPending) return <PageLoader label="正在载入文章…" />
  if (editionQuery.isError) {
    if (editionQuery.error instanceof ApiError && editionQuery.error.status === 404) {
      return (
        <div className="mx-auto max-w-2xl px-5 py-16">
          <EmptyState
            title="未找到这一期新闻包"
            description="该日期可能还没有已发布版本。"
            action={
              <Link to="/" className="text-[12px] font-semibold text-accentdark underline underline-offset-4">
                返回今日阅读
              </Link>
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
  if (!found) {
    return (
      <div className="mx-auto max-w-2xl px-5 py-16">
        <EmptyState
          title="事件不存在或已被新版本替换"
          description="发布版本不可变；如果你从旧链接进入，该事件可能属于已经更新的历史版本。"
          action={
            <Link to={backTo} className="text-[12px] font-semibold text-accentdark underline underline-offset-4">
              返回 {formatMonthDay(date)} 新闻包
            </Link>
          }
        />
      </div>
    )
  }

  const { item, section } = found
  const index = entries.findIndex((entry) => entry.item.id === item.id)
  const minutes = Math.max(1, Math.ceil((charCount(item.summary) + charCount(item.detail_markdown)) / 400))
  const selectionCardKey = anchor
    ? anchor.start_offset + ':' + anchor.end_offset + ':' + anchor.selected_text.length
    : 'none'

  return (
    <>
      <div className="mx-auto grid max-w-[1390px] gap-7 px-5 py-8 sm:px-6 md:grid-cols-[150px_minmax(0,1fr)] md:gap-8 md:py-9 lg:grid-cols-[190px_minmax(0,1fr)_245px] lg:gap-11 lg:px-9 lg:py-[34px]">
        <aside className="hidden min-w-0 md:block">
          <div className="sticky top-[100px] lg:top-[104px]">
            <div className="mb-3.5 mt-1 text-[9px] font-bold tracking-[1.8px] text-faint">READING NOW</div>
            <Link
              to={backTo}
              className="inline-flex items-center gap-1.5 text-[11px] text-muted transition-colors hover:text-accent"
            >
              <ArrowLeft className="h-3.5 w-3.5" aria-hidden="true" /> 返回本期简报
            </Link>
            <div className="mt-5 border-t border-line px-2 pt-4">
              <div className="mb-1.5 text-[9px] font-bold tracking-[1.8px] text-faint">ARTICLE POSITION</div>
              <div className="font-serif text-[24px] leading-none text-ink">
                {String(index + 1).padStart(2, '0')}
                <span className="ml-1 text-[12px] text-faint">/ {entries.length}</span>
              </div>
              <div className={cx('mt-3 text-[10px] font-semibold', sectionAccentClass(section.kind))}>
                {sectionLabel(section.kind)} · {section.kind === 'follow_up' ? '来自划词' : '分类整理'}
              </div>
              <div className="mt-4 text-[9px] leading-[1.9] text-faint">{formatMonthDay(date)} 新闻包</div>
            </div>
          </div>
        </aside>

        <article className="min-w-0">
          <header className="mb-6 border-b border-line pb-5 sm:mb-[25px]">
            <div className="mb-2.5 flex flex-wrap items-center gap-1.5 text-[10px] text-muted">
              <span className={cx('font-semibold tracking-[0.3px]', sectionAccentClass(section.kind))}>
                {sectionLabel(section.kind)}
              </span>
              <span className="text-faint">/</span>
              <span>
                {section.kind === 'follow_up' ? '关注追踪结果' : item.importance >= 8 ? '今日重点' : '事件整理'}
              </span>
            </div>
            <h1 className="mb-3 mt-2 font-serif text-[27px] font-semibold leading-[1.45] tracking-[-0.4px] text-ink sm:text-[32px]">
              {item.title}
            </h1>
            {item.summary ? (
              <p className="mb-3.5 text-[12px] leading-[1.8] text-muted sm:text-[13px]">{item.summary}</p>
            ) : null}
            <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-[10px] text-faint">
              <span>Foundation AI 整理</span>
              <span>·</span>
              <span>{item.sources.length} 个来源交叉核验</span>
              <span>·</span>
              <span>约 {minutes} 分钟</span>
              {item.follow_run_id ? (
                <>
                  <span>·</span>
                  <span className="text-green">关联划词关注</span>
                </>
              ) : null}
            </div>
          </header>

          {anchor ? (
            <div className="mb-4 flex items-start gap-2 rounded-lg bg-accentbg px-3 py-2.5 text-[11px] leading-5 text-accentdark">
              <Sparkles className="mt-0.5 h-3.5 w-3.5 flex-none" aria-hidden="true" />
              <span>
                已选中 {charCount(anchor.selected_text)} 字 ·{' '}
                {isDesktop ? '可在右侧设置追踪方式' : '可在下方设置追踪方式'}
              </span>
            </div>
          ) : null}
          {selectionWarning ? (
            <div
              role="alert"
              className="mb-4 rounded-lg border border-danger bg-dangerbg px-3 py-2.5 text-[11px] leading-5 text-danger"
            >
              {selectionWarning}
            </div>
          ) : null}

          <div ref={bodyRef} className="mb-7 select-text">
            {item.detail_markdown.trim() ? (
              <Markdown content={item.detail_markdown} className="article-body" />
            ) : (
              <p className="text-[13px] leading-7 text-muted">该事件暂无详细整理内容，请查看摘要与来源。</p>
            )}
          </div>

          <div className="rounded-lg border border-line bg-paper2 px-4 py-3 text-[10px] leading-5 text-faint">
            用鼠标或触屏在正文中选择一段文字，即可设置“次日了解一次”或“持续关注”。已保存的划词会在正文中高亮显示。
          </div>
        </article>

        <aside className="hidden min-w-0 lg:block">
          <div className="sticky top-[104px]">
            <div className="mb-5 border-b border-line pb-5">
              {anchor ? (
                <FollowSelectionCard
                  key={selectionCardKey}
                  anchor={anchor}
                  saving={createFollow.isPending}
                  onSave={saveFollow}
                  onCancel={clearSelection}
                />
              ) : (
                <div className="rounded-[10px] border border-dashed border-[#d8d1c5] bg-paper2 p-4">
                  <div className="mb-1 flex items-center gap-2 text-[12px] font-bold text-ink">
                    <Bookmark className="h-4 w-4 text-accent" aria-hidden="true" /> 划词关注
                  </div>
                  <p className="text-[11px] leading-[1.8] text-muted">
                    在正文中选中一段文字，这里会出现“次日了解一次”和“持续关注”设置。你还可以补充希望重点了解的问题。
                  </p>
                </div>
              )}
            </div>

            {itemFollows.length > 0 ? (
              <div className="mb-5 border-b border-line pb-5">
                <h3 className="mb-3 flex items-center justify-between text-[11px] font-bold text-ink">
                  本文的划词 <span className="text-[9px] font-normal text-faint">{itemFollows.length}</span>
                </h3>
                <div className="grid gap-2">
                  {itemFollows.map((follow) => {
                    const badge = followStatusView(follow)
                    return (
                      <Link
                        key={follow.id}
                        to={'/follow-ups/' + follow.id}
                        className="block rounded-lg border border-line bg-paper px-3 py-2.5 transition-colors hover:border-[#c7c0b5]"
                      >
                        <p className="line-clamp-2 font-serif text-[12px] leading-5 text-ink">
                          “{truncateText(follow.selected_text, 70)}”
                        </p>
                        <div className="mt-1.5 flex items-center justify-between gap-2">
                          <Badge tone={badge.tone}>{badge.label}</Badge>
                          <span className="text-[9px] text-faint">{formatMonthDay(follow.edition_date)}</span>
                        </div>
                      </Link>
                    )
                  })}
                </div>
              </div>
            ) : null}

            <div className="border-b border-line pb-5">
              <h3 className="mb-3 flex items-center justify-between text-[11px] font-bold text-ink">
                本文来源 <span className="text-[9px] font-normal text-faint">{item.sources.length}</span>
              </h3>
              <SourceList sources={item.sources} timezone={timezone} />
            </div>
          </div>
        </aside>
      </div>

      {anchor && !isDesktop ? (
        <div className="fixed inset-x-0 bottom-0 z-40 border-t border-line bg-paper2 p-4 shadow-card animate-sheetUp pb-safe lg:hidden">
          <div className="mx-auto max-h-[72vh] max-w-xl overflow-y-auto">
            <FollowSelectionCard
              key={selectionCardKey}
              anchor={anchor}
              saving={createFollow.isPending}
              onSave={saveFollow}
              onCancel={clearSelection}
            />
          </div>
        </div>
      ) : null}
    </>
  )
}
