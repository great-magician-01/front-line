import { useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { ArrowLeft, Clock3, Pause, PencilLine, Play, RotateCcw, X } from 'lucide-react'
import { api, ApiError, errorMessage } from '../lib/api'
import { useAuth } from '../context/AuthContext'
import { formatDateTime, formatMonthDay, versionLabel } from '../lib/format'
import { followCanRetry, followIsTerminal, followStatusView } from '../lib/status'
import { useFollowUpCommands } from '../lib/useFollowUpCommands'
import type { FollowUpSummary } from '../lib/types'
import { FollowRunList } from '../components/FollowRunList'
import { FollowCancelDialog, FollowNoteDialog } from '../components/FollowUpDialogs'
import { Badge, Button, EmptyState, ErrorState, PageLoader, buttonClass } from '../components/ui'

const modeLabel: Record<FollowUpSummary['mode'], string> = {
  once: '次日了解一次',
  continuous: '持续关注',
}

export function FollowUpDetailPage() {
  const { id = '' } = useParams()
  const { timezone } = useAuth()
  const [editOpen, setEditOpen] = useState(false)
  const [cancelOpen, setCancelOpen] = useState(false)
  const detailQuery = useQuery({
    queryKey: ['follow-up', id],
    queryFn: ({ signal }) => api.followUp(id, signal),
    enabled: id.length > 0,
    retry: false,
  })
  const { update, retry } = useFollowUpCommands()

  if (detailQuery.isPending) return <PageLoader label="正在载入关注详情…" />
  if (detailQuery.isError) {
    if (detailQuery.error instanceof ApiError && detailQuery.error.status === 404) {
      return (
        <div className="mx-auto max-w-2xl px-5 py-16">
          <EmptyState
            title="未找到这条关注"
            description="它可能不存在，或者不属于当前账号。"
            action={
              <Link to="/follow-ups" className={buttonClass('primary', 'md')}>
                返回我的关注
              </Link>
            }
          />
        </div>
      )
    }
    return (
      <div className="mx-auto max-w-2xl px-5 py-16">
        <ErrorState message={errorMessage(detailQuery.error)} onRetry={() => void detailQuery.refetch()} />
      </div>
    )
  }
  const detail = detailQuery.data
  if (!detail) return null
  const follow = detail.follow_up
  const badge = followStatusView(follow)
  const terminal = followIsTerminal(follow)
  const busy =
    (update.isPending && update.variables?.follow_up_id === follow.id) ||
    (retry.isPending && retry.variables === follow.id)

  return (
    <div className="mx-auto grid max-w-[1180px] gap-7 px-5 py-8 sm:px-6 md:grid-cols-[150px_minmax(0,1fr)] md:gap-8 md:py-9 lg:grid-cols-[190px_minmax(0,1fr)] lg:gap-11 lg:px-9 lg:py-[34px]">
      <aside className="hidden min-w-0 md:block">
        <div className="sticky top-[100px] lg:top-[104px]">
          <div className="mb-3.5 mt-1 text-[9px] font-bold tracking-[1.8px] text-faint">FOLLOW-UP DETAIL</div>
          <Link
            to="/follow-ups"
            className="inline-flex items-center gap-1.5 text-[11px] text-muted transition-colors hover:text-accent"
          >
            <ArrowLeft className="h-3.5 w-3.5" aria-hidden="true" /> 返回我的关注
          </Link>
          <div className="mt-6 border-t border-line px-2 pt-4 text-[10px] leading-[1.9] text-faint">
            关注意图与执行结果通过任务 ID 对齐。未发布或无新进展的结果不会被伪装成新内容。
          </div>
        </div>
      </aside>

      <main className="mx-auto w-full min-w-0 max-w-[850px]">
        <Link
          to="/follow-ups"
          className="mb-4 inline-flex items-center gap-1.5 text-[11px] text-muted transition-colors hover:text-accent md:hidden"
        >
          <ArrowLeft className="h-3.5 w-3.5" aria-hidden="true" /> 返回我的关注
        </Link>

        <header className="mb-5 border-b border-line pb-5">
          <div className="mb-1.5 text-[10px] font-bold tracking-[1.7px] text-accent">FOLLOW-UP DETAIL</div>
          <div className="flex flex-wrap items-start justify-between gap-3">
            <h1 className="font-serif text-[27px] font-semibold leading-[1.4] text-ink sm:text-[30px]">
              {follow.item_title || '划词关注'}
            </h1>
            <Badge tone={badge.tone} className="mt-1">
              {badge.label}
            </Badge>
          </div>
          <p className="mt-2 text-[11px] leading-6 text-muted">
            来自 {formatMonthDay(follow.edition_date)} 新闻包的划词关注。
          </p>
        </header>

        <section className="mb-4 rounded-xl border border-line bg-paper2 p-5">
          <div className="mb-2.5 text-[9px] font-bold tracking-[1.6px] text-accent">SELECTED TEXT / 划词原文</div>
          <blockquote className="border-l-2 border-[#b7b1a6] pl-4 font-serif text-[16px] leading-[1.95] text-ink">
            {follow.prefix ? <span className="text-faint">{follow.prefix}</span> : null}
            <mark className="bg-[#f5d9c9] px-0.5 text-ink">{follow.selected_text}</mark>
            {follow.suffix ? <span className="text-faint">{follow.suffix}</span> : null}
          </blockquote>
          <div className="mt-3 flex flex-wrap gap-x-4 gap-y-1 text-[10px] text-faint">
            <span>关注方式：{modeLabel[follow.mode]}</span>
            <span>来源版本：{versionLabel(follow.document_version_id)}</span>
            <span>
              偏移：{follow.start_offset}–{follow.end_offset}
            </span>
          </div>
        </section>

        {follow.note ? (
          <section className="mb-4 rounded-xl border border-line bg-paper px-5 py-4">
            <div className="mb-1 text-[9px] font-bold tracking-[1.6px] text-faint">YOUR NOTE / 你的备注</div>
            <p className="text-[12px] leading-[1.9] text-[#4e5754]">{follow.note}</p>
          </section>
        ) : null}

        <section className="mb-5 grid grid-cols-2 gap-x-5 gap-y-2 rounded-xl border border-line bg-paper px-5 py-4 text-[11px] leading-6 sm:grid-cols-3">
          <div>
            <div className="text-[9px] text-faint">创建时间</div>
            <div className="text-ink">{formatDateTime(follow.created_at, timezone)}</div>
          </div>
          <div>
            <div className="text-[9px] text-faint">最近检查</div>
            <div className="text-ink">
              {follow.last_checked_at ? formatDateTime(follow.last_checked_at, timezone) : '尚未检查'}
            </div>
          </div>
          <div>
            <div className="text-[9px] text-faint">执行统计</div>
            <div className="text-ink">
              已执行 {follow.run_count} 次 · 累计 {follow.result_count} 条结果
            </div>
          </div>
        </section>

        <div className="mb-5 flex flex-wrap items-center gap-2">
          {follow.mode === 'continuous' && follow.status === 'active' ? (
            <Button
              variant="secondary"
              size="md"
              disabled={busy}
              onClick={() => update.mutate({ follow_up_id: follow.id, action: 'pause' })}
            >
              <Pause className="h-3.5 w-3.5" aria-hidden="true" /> 暂停
            </Button>
          ) : null}
          {follow.mode === 'continuous' && follow.status === 'paused' ? (
            <Button
              variant="secondary"
              size="md"
              disabled={busy}
              onClick={() => update.mutate({ follow_up_id: follow.id, action: 'resume' })}
            >
              <Play className="h-3.5 w-3.5" aria-hidden="true" /> 恢复
            </Button>
          ) : null}
          {!terminal ? (
            <Button variant="secondary" size="md" disabled={busy} onClick={() => setEditOpen(true)}>
              <PencilLine className="h-3.5 w-3.5" aria-hidden="true" /> 编辑备注
            </Button>
          ) : null}
          {followCanRetry(follow) ? (
            <Button variant="primary" size="md" disabled={busy} onClick={() => retry.mutate(follow.id)}>
              <RotateCcw className="h-3.5 w-3.5" aria-hidden="true" /> 重试
            </Button>
          ) : null}
          {!terminal ? (
            <Button variant="secondary" size="md" disabled={busy} onClick={() => setCancelOpen(true)}>
              <X className="h-3.5 w-3.5" aria-hidden="true" /> 取消关注
            </Button>
          ) : null}
        </div>

        {follow.retry_requested ? (
          <div className="mb-4 rounded-lg border border-[#e3d3b4] bg-yellowbg px-3.5 py-2.5 text-[11px] leading-5 text-yellow">
            已请求重试，下一次 NAS 拉取关注任务时会创建新的执行记录。
          </div>
        ) : null}

        <section>
          <div className="mb-3 flex flex-wrap items-end justify-between gap-2 border-b border-line pb-3">
            <div>
              <div className="text-[9px] font-bold tracking-[1.6px] text-accent">EXECUTION HISTORY</div>
              <h2 className="mt-1 font-serif text-[20px] font-semibold text-ink">执行历史</h2>
            </div>
            <span className="text-[10px] text-faint">共 {detail.runs.length} 次执行记录</span>
          </div>
          <p className="mb-4 text-[11px] leading-6 text-muted">
            按时间倒序展示。失败的记录会继续保留；一次性关注手动重试后，会在下一次 NAS
            拉取时创建新的执行记录并递增次数。
          </p>
          {detail.runs.length === 0 ? (
            <EmptyState
              icon={<Clock3 className="h-[18px] w-[18px]" aria-hidden="true" />}
              title="尚无执行记录"
              description="关注会在下一次 NAS 任务拉取时进入队列。仅查看列表或详情不会创建任务。"
              className="bg-paper"
            />
          ) : (
            <FollowRunList runs={detail.runs} followStatus={follow.status} timezone={timezone} />
          )}
        </section>
      </main>

      {editOpen ? (
        <FollowNoteDialog
          follow={follow}
          saving={update.isPending}
          onClose={() => setEditOpen(false)}
          onSave={(note) =>
            update.mutate(
              { follow_up_id: follow.id, action: 'update_note', note },
              { onSuccess: () => setEditOpen(false) },
            )
          }
        />
      ) : null}
      {cancelOpen ? (
        <FollowCancelDialog
          follow={follow}
          saving={update.isPending}
          onClose={() => setCancelOpen(false)}
          onConfirm={() =>
            update.mutate({ follow_up_id: follow.id, action: 'cancel' }, { onSuccess: () => setCancelOpen(false) })
          }
        />
      ) : null}
    </div>
  )
}
