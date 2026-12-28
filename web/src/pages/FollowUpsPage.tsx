import { useMemo, useState } from 'react'
import { Link } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { Bookmark, Clock3 } from 'lucide-react'
import { errorMessage, fetchAllFollowUps } from '../lib/api'
import { useAuth } from '../context/AuthContext'
import { useFollowUpCommands } from '../lib/useFollowUpCommands'
import type { FollowUpSummary } from '../lib/types'
import { FollowUpCard } from '../components/FollowUpCard'
import { FollowCancelDialog, FollowNoteDialog } from '../components/FollowUpDialogs'
import { buttonClass, EmptyState, ErrorState, PageLoader } from '../components/ui'

type Filter = 'all' | 'continuous' | 'once' | 'completed'

const filters: Array<{ key: Filter; label: string }> = [
  { key: 'all', label: '全部关注' },
  { key: 'continuous', label: '持续主题' },
  { key: 'once', label: '一次性问题' },
  { key: 'completed', label: '已完成' },
]

function matchesFilter(follow: FollowUpSummary, filter: Filter): boolean {
  if (filter === 'all') return true
  if (filter === 'continuous') return follow.mode === 'continuous'
  if (filter === 'once') return follow.mode === 'once'
  return follow.status === 'completed'
}

export function FollowUpsPage() {
  const { timezone } = useAuth()
  const [filter, setFilter] = useState<Filter>('all')
  const [editTarget, setEditTarget] = useState<FollowUpSummary | null>(null)
  const [cancelTarget, setCancelTarget] = useState<FollowUpSummary | null>(null)
  const followUpsQuery = useQuery({ queryKey: ['follow-ups'], queryFn: ({ signal }) => fetchAllFollowUps(signal) })
  const { update, retry } = useFollowUpCommands()

  const items = useMemo(() => followUpsQuery.data?.items ?? [], [followUpsQuery.data])
  const stats = followUpsQuery.data?.stats
  const counts = useMemo<Record<Filter, number>>(
    () => ({
      all: items.length,
      continuous: items.filter((item) => item.mode === 'continuous').length,
      once: items.filter((item) => item.mode === 'once').length,
      completed: items.filter((item) => item.status === 'completed').length,
    }),
    [items],
  )
  const filtered = items.filter((item) => matchesFilter(item, filter))

  const isBusy = (follow: FollowUpSummary) =>
    (update.isPending && update.variables?.follow_up_id === follow.id) ||
    (retry.isPending && retry.variables === follow.id)

  return (
    <div className="mx-auto grid max-w-[1180px] gap-7 px-5 py-8 sm:px-6 md:grid-cols-[150px_minmax(0,1fr)] md:gap-8 md:py-9 lg:grid-cols-[190px_minmax(0,1fr)] lg:gap-11 lg:px-9 lg:py-[34px]">
      <aside className="hidden min-w-0 md:block">
        <div className="sticky top-[100px] lg:top-[104px]">
          <div className="mb-3.5 mt-1 text-[9px] font-bold tracking-[1.8px] text-faint">YOUR INTERESTS</div>
          <p className="px-2 text-[11px] leading-[1.9] text-muted">
            从一次划词开始，让明天的简报更贴近你真正关心的问题。一次性问题完成后会归档，持续主题可以随时暂停或恢复。
          </p>
          <div className="mt-6 border-t border-line px-2 pt-4 text-[10px] leading-[1.9] text-faint">
            <Clock3 className="mb-1.5 h-3.5 w-3.5 text-green" aria-hidden="true" />
            今日新增关注将在下一次 NAS 任务拉取时进入队列。查看列表与详情不会创建执行记录。
          </div>
        </div>
      </aside>

      <main className="mx-auto w-full min-w-0 max-w-[850px]">
        <header className="mb-5 border-b border-line pb-5">
          <div className="mb-1.5 text-[10px] font-bold tracking-[1.7px] text-accent">FOLLOW-UP LIBRARY</div>
          <h1 className="font-serif text-[30px] font-medium leading-tight text-ink sm:text-[32px]">我的关注</h1>
          <p className="mt-2 text-[12px] leading-6 text-muted">管理一次性问题与持续主题，并回看每一次追踪结果。</p>
        </header>

        {followUpsQuery.isPending ? (
          <PageLoader label="正在载入关注列表…" />
        ) : followUpsQuery.isError ? (
          <ErrorState message={errorMessage(followUpsQuery.error)} onRetry={() => void followUpsQuery.refetch()} />
        ) : (
          <>
            <div className="mb-5 grid grid-cols-3 overflow-hidden rounded-lg border border-line bg-paper2">
              <div className="border-r border-line px-4 py-3.5 sm:px-[18px]">
                <strong className="block font-serif text-[24px] font-medium leading-tight text-ink">
                  {stats?.continuous_active ?? 0}
                </strong>
                <span className="text-[10px] text-muted">持续关注中</span>
              </div>
              <div className="border-r border-line px-4 py-3.5 sm:px-[18px]">
                <strong className="block font-serif text-[24px] font-medium leading-tight text-ink">
                  {stats?.once_pending ?? 0}
                </strong>
                <span className="text-[10px] text-muted">一次性等待搜索</span>
              </div>
              <div className="px-4 py-3.5 sm:px-[18px]">
                <strong className="block font-serif text-[24px] font-medium leading-tight text-ink">
                  {stats?.today_updates ?? 0}
                </strong>
                <span className="text-[10px] text-muted">今日有新进展</span>
              </div>
            </div>

            {stats && stats.failed_once > 0 ? (
              <div className="mb-4 rounded-lg border border-danger bg-dangerbg px-3.5 py-2.5 text-[11px] leading-5 text-danger">
                有 {stats.failed_once} 条一次性关注上次执行失败，可在对应卡片上点击“重试”，下一次 NAS
                拉取时会创建新的执行记录。
              </div>
            ) : null}

            <div
              className="-mx-1 mb-3 flex items-center gap-1 overflow-x-auto px-1 hide-scrollbar"
              role="tablist"
              aria-label="关注筛选"
            >
              {filters.map((item) => {
                const active = filter === item.key
                return (
                  <button
                    key={item.key}
                    type="button"
                    role="tab"
                    aria-selected={active}
                    onClick={() => setFilter(item.key)}
                    className={
                      'whitespace-nowrap px-2.5 py-2 text-[11px] transition-colors ' +
                      (active ? 'font-bold text-accent' : 'text-muted hover:text-ink')
                    }
                  >
                    {item.label}
                    <span className="ml-1 text-[9px] font-normal text-faint">{counts[item.key]}</span>
                  </button>
                )
              })}
            </div>

            {items.length === 0 ? (
              <EmptyState
                icon={<Bookmark className="h-[18px] w-[18px]" aria-hidden="true" />}
                title="还没有关注"
                description="在新闻阅读页选中一段正文，就可以让 Foundation 在下一次任务中继续追踪这个主题。"
                action={
                  <Link to="/" className={buttonClass('primary', 'md')}>
                    去阅读今日新闻
                  </Link>
                }
                className="bg-paper"
              />
            ) : filtered.length === 0 ? (
              <EmptyState
                title="这个筛选下暂时没有关注"
                description="切换其他筛选条件，或者回到阅读页添加新的划词关注。"
                className="bg-paper"
              />
            ) : (
              <div>
                {filtered.map((follow) => (
                  <FollowUpCard
                    key={follow.id}
                    follow={follow}
                    timezone={timezone}
                    busy={isBusy(follow)}
                    onPause={() => update.mutate({ follow_up_id: follow.id, action: 'pause' })}
                    onResume={() => update.mutate({ follow_up_id: follow.id, action: 'resume' })}
                    onCancel={() => setCancelTarget(follow)}
                    onEditNote={() => setEditTarget(follow)}
                    onRetry={() => retry.mutate(follow.id)}
                  />
                ))}
              </div>
            )}
            {items.length > 0 ? (
              <p className="mt-5 text-[10px] leading-5 text-faint">
                共 {items.length} 条关注；一次性关注完成后不会再次自动检查，持续关注每天检查新进展。
              </p>
            ) : null}
          </>
        )}
      </main>

      {editTarget ? (
        <FollowNoteDialog
          follow={editTarget}
          saving={update.isPending}
          onClose={() => setEditTarget(null)}
          onSave={(note) =>
            update.mutate(
              { follow_up_id: editTarget.id, action: 'update_note', note },
              { onSuccess: () => setEditTarget(null) },
            )
          }
        />
      ) : null}
      {cancelTarget ? (
        <FollowCancelDialog
          follow={cancelTarget}
          saving={update.isPending}
          onClose={() => setCancelTarget(null)}
          onConfirm={() =>
            update.mutate(
              { follow_up_id: cancelTarget.id, action: 'cancel' },
              { onSuccess: () => setCancelTarget(null) },
            )
          }
        />
      ) : null}
    </div>
  )
}
