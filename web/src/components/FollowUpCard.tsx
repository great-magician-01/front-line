import type { ReactNode } from 'react'
import { Link } from 'react-router-dom'
import {
  Bookmark,
  CircleAlert,
  CircleCheck,
  Clock3,
  Pause,
  PencilLine,
  Play,
  RotateCcw,
  Sparkles,
  X,
} from 'lucide-react'
import type { FollowUpSummary } from '../lib/types'
import { formatClockTime, formatMonthDay, formatTimestampDate } from '../lib/format'
import { cx } from '../lib/cn'
import { followCanRetry, followStatusView, followIsTerminal } from '../lib/status'
import { Badge, Button, buttonClass } from './ui'

interface FollowUpCardProps {
  follow: FollowUpSummary
  timezone: string
  busy?: boolean
  onPause: () => void
  onResume: () => void
  onCancel: () => void
  onEditNote: () => void
  onRetry: () => void
}

export function FollowUpCard({
  follow,
  timezone,
  busy = false,
  onPause,
  onResume,
  onCancel,
  onEditNote,
  onRetry,
}: FollowUpCardProps) {
  const badge = followStatusView(follow)
  const latest = follow.latest_run
  const terminal = followIsTerminal(follow)
  const iconTone =
    follow.status === 'paused' || follow.status === 'pending'
      ? 'bg-yellowbg text-yellow'
      : follow.mode === 'once'
        ? 'bg-accentbg text-accent'
        : 'bg-greenbg text-green'

  let updateLine: ReactNode = null
  if (follow.retry_requested) {
    updateLine = (
      <div className="mt-3 flex items-start gap-2 border-t border-line pt-3 text-[11px] leading-5 text-yellow">
        <Clock3 className="mt-0.5 h-3.5 w-3.5 flex-none" aria-hidden="true" />
        已请求重试，将在下一次 NAS 任务中创建新的执行记录。
      </div>
    )
  } else if (latest?.status === 'completed') {
    updateLine = (
      <div className="mt-3 flex items-start gap-2 border-t border-line pt-3 text-[11px] leading-5 text-green">
        <CircleCheck className="mt-0.5 h-3.5 w-3.5 flex-none" aria-hidden="true" />
        <span>
          最近进展：{latest.result_title || '已生成关注结果'} · 已收入 {formatMonthDay(latest.target_edition_date)}{' '}
          新闻包
        </span>
      </div>
    )
  } else if (latest?.status === 'no_update') {
    updateLine = (
      <div className="mt-3 flex items-start gap-2 border-t border-line pt-3 text-[11px] leading-5 text-muted">
        <Clock3 className="mt-0.5 h-3.5 w-3.5 flex-none" aria-hidden="true" />
        <span>最近检查：未发现实质新进展（{formatMonthDay(latest.target_edition_date)}），未发布重复内容。</span>
      </div>
    )
  } else if (latest?.status === 'failed') {
    updateLine = (
      <div className="mt-3 flex items-start gap-2 border-t border-line pt-3 text-[11px] leading-5 text-danger">
        <CircleAlert className="mt-0.5 h-3.5 w-3.5 flex-none" aria-hidden="true" />
        <span>最近执行失败：{latest.last_error || '关注任务执行失败'}</span>
      </div>
    )
  } else if (latest?.status === 'pending') {
    updateLine = (
      <div className="mt-3 flex items-start gap-2 border-t border-line pt-3 text-[11px] leading-5 text-muted">
        <Clock3 className="mt-0.5 h-3.5 w-3.5 flex-none" aria-hidden="true" />
        <span>
          {follow.status === 'paused'
            ? '已暂停：不会创建新的检查任务，恢复后从下一次任务继续。'
            : follow.status === 'cancelled'
              ? '已取消：尚未执行的任务不会继续。'
              : '等待 NAS 下一次任务拉取并执行。'}
        </span>
      </div>
    )
  } else if (follow.status === 'active') {
    updateLine = (
      <div className="mt-3 flex items-start gap-2 border-t border-line pt-3 text-[11px] leading-5 text-muted">
        <Clock3 className="mt-0.5 h-3.5 w-3.5 flex-none" aria-hidden="true" />
        <span>将在 NAS 下一次每日任务中开始检查。</span>
      </div>
    )
  } else if (follow.status === 'pending') {
    updateLine = (
      <div className="mt-3 flex items-start gap-2 border-t border-line pt-3 text-[11px] leading-5 text-muted">
        <Clock3 className="mt-0.5 h-3.5 w-3.5 flex-none" aria-hidden="true" />
        <span>等待 NAS 下一次任务拉取。</span>
      </div>
    )
  }

  return (
    <article className="mb-3 rounded-[10px] border border-line bg-paper p-5">
      <div className="flex items-start gap-3">
        <div className={cx('grid h-9 w-9 flex-none place-items-center rounded-lg', iconTone)}>
          {follow.mode === 'continuous' && follow.status === 'active' ? (
            <Sparkles className="h-[17px] w-[17px]" aria-hidden="true" />
          ) : follow.mode === 'continuous' && follow.status === 'paused' ? (
            <Clock3 className="h-[17px] w-[17px]" aria-hidden="true" />
          ) : (
            <Bookmark className="h-[17px] w-[17px]" aria-hidden="true" />
          )}
        </div>
        <div className="min-w-0 flex-1">
          <div className="flex flex-wrap items-start justify-between gap-2">
            <h2 className="font-serif text-[17px] font-semibold leading-snug text-ink">
              {follow.item_title || '划词关注'}
            </h2>
            <Badge tone={badge.tone}>{badge.label}</Badge>
          </div>
          <p className="mt-1 line-clamp-2 text-[11px] leading-[1.7] text-muted">来自划词：“{follow.selected_text}”</p>
        </div>
      </div>

      {follow.note ? (
        <div className="mt-3.5 rounded-md bg-paper2 px-3 py-2.5 text-[11px] leading-6 text-[#656a65]">
          你的备注：{follow.note}
        </div>
      ) : null}

      <div className="mt-3.5 flex flex-wrap items-center gap-x-4 gap-y-1.5 text-[10px] text-faint">
        <span>创建于 {formatTimestampDate(follow.created_at, timezone)}</span>
        {follow.last_checked_at ? <span>最近检查 {formatClockTime(follow.last_checked_at, timezone)}</span> : null}
        <span>已执行 {follow.run_count} 次</span>
        <span>累计 {follow.result_count} 条结果</span>
      </div>

      <div className="mt-3 flex flex-wrap items-center gap-2">
        <Link to={'/follow-ups/' + follow.id} className={buttonClass('secondary', 'sm')}>
          查看结果
        </Link>
        {follow.mode === 'continuous' && follow.status === 'active' ? (
          <Button variant="secondary" size="sm" disabled={busy} onClick={onPause}>
            <Pause className="h-3 w-3" aria-hidden="true" /> 暂停
          </Button>
        ) : null}
        {follow.mode === 'continuous' && follow.status === 'paused' ? (
          <Button variant="secondary" size="sm" disabled={busy} onClick={onResume}>
            <Play className="h-3 w-3" aria-hidden="true" /> 恢复
          </Button>
        ) : null}
        {!terminal ? (
          <Button variant="secondary" size="sm" disabled={busy} onClick={onEditNote}>
            <PencilLine className="h-3 w-3" aria-hidden="true" /> 编辑备注
          </Button>
        ) : null}
        {followCanRetry(follow) ? (
          <Button variant="primary" size="sm" disabled={busy} onClick={onRetry}>
            <RotateCcw className="h-3 w-3" aria-hidden="true" /> 重试
          </Button>
        ) : null}
        {!terminal ? (
          <Button variant="secondary" size="sm" disabled={busy} onClick={onCancel}>
            <X className="h-3 w-3" aria-hidden="true" /> 取消
          </Button>
        ) : null}
      </div>

      {updateLine}
    </article>
  )
}
