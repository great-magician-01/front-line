import { CircleAlert, CircleCheck, Clock3 } from 'lucide-react'
import type { FollowRun, FollowUpSummary } from '../lib/types'
import { formatClockTime, formatDateTime, formatMonthDay } from '../lib/format'
import { runStatusView } from '../lib/status'
import { Badge } from './ui'
import { Markdown } from './Markdown'
import { SourceList } from './SourceList'

export function FollowRunList({
  runs,
  followStatus,
  timezone,
}: {
  runs: FollowRun[]
  followStatus: FollowUpSummary['status']
  timezone: string
}) {
  if (runs.length === 0) return null
  return (
    <div className="grid gap-3.5">
      {runs.map((run) => {
        const badge = runStatusView(run, followStatus)
        return (
          <article key={run.id} className="rounded-[10px] border border-line bg-paper p-5">
            <div className="flex flex-wrap items-start justify-between gap-2">
              <div className="flex flex-wrap items-center gap-2">
                <Badge tone={badge.tone}>{badge.label}</Badge>
                <span className="text-[11px] font-semibold text-ink">第 {run.attempt_number} 次执行</span>
                <span className="text-[10px] text-faint">目标 {formatMonthDay(run.target_edition_date)} 新闻包</span>
              </div>
              <span className="text-[10px] text-faint">记录于 {formatClockTime(run.created_at, timezone)}</span>
            </div>

            <div className="mt-3 flex flex-wrap gap-x-5 gap-y-1 text-[10px] text-faint">
              <span>创建 {formatDateTime(run.created_at, timezone)}</span>
              <span>
                {run.last_pulled_at
                  ? '最近拉取 ' + formatDateTime(run.last_pulled_at, timezone) + '（共 ' + run.pull_count + ' 次）'
                  : '尚未被 NAS 拉取'}
              </span>
              {run.completed_at ? <span>结束 {formatDateTime(run.completed_at, timezone)}</span> : null}
            </div>

            {run.status === 'pending' ? (
              <div className="mt-3.5 flex items-start gap-2 rounded-md bg-paper2 px-3 py-2.5 text-[11px] leading-6 text-muted">
                <Clock3 className="mt-1 h-3.5 w-3.5 flex-none" aria-hidden="true" />
                {followStatus === 'paused'
                  ? '这条关注已暂停，本次检查在恢复前不会执行。'
                  : followStatus === 'cancelled'
                    ? '这条关注已取消，本次检查不会执行。'
                    : run.last_pulled_at
                      ? 'NAS 已拉取该任务但尚未确认结果；再次拉取时会继续返回同一任务，不会重复建任务。'
                      : '等待 NAS 下一次任务拉取并执行。'}
              </div>
            ) : null}

            {run.status === 'no_update' ? (
              <div className="mt-3.5 flex items-start gap-2 rounded-md bg-paper2 px-3 py-2.5 text-[11px] leading-6 text-muted">
                <Clock3 className="mt-1 h-3.5 w-3.5 flex-none" aria-hidden="true" />
                本次检查未发现可靠的新进展，因此没有发布重复内容。
              </div>
            ) : null}

            {run.status === 'failed' ? (
              <div className="mt-3.5 flex items-start gap-2 rounded-md border border-danger bg-dangerbg px-3 py-2.5 text-[11px] leading-6 text-danger">
                <CircleAlert className="mt-0.5 h-3.5 w-3.5 flex-none" aria-hidden="true" />
                <span>执行失败：{run.last_error || '关注任务执行失败'}</span>
              </div>
            ) : null}

            {run.status === 'completed' && run.result_item ? (
              <div className="mt-4 border-t border-line pt-4">
                <div className="mb-2 flex items-center gap-2 text-[9px] font-bold tracking-[1.6px] text-green">
                  <CircleCheck className="h-3.5 w-3.5" aria-hidden="true" /> TRACKING RESULT / 追踪结果
                </div>
                <h3 className="font-serif text-[17px] font-semibold leading-[1.55] text-ink">
                  {run.result_item.title}
                </h3>
                {run.result_item.summary ? (
                  <p className="mt-1.5 text-[12px] leading-[1.8] text-muted">{run.result_item.summary}</p>
                ) : null}
                <Markdown content={run.result_item.detail_markdown} className="article-body mt-4 text-[15px]" />
                <div className="mt-5 rounded-lg bg-paper2 p-4">
                  <h4 className="mb-3 text-[11px] font-bold text-ink">结果来源</h4>
                  <SourceList sources={run.result_item.sources} timezone={timezone} />
                </div>
                <p className="mt-2.5 text-[10px] text-faint">
                  已收入 {formatMonthDay(run.target_edition_date)} 新闻包。
                </p>
              </div>
            ) : null}

            {run.status === 'completed' && !run.result_item ? (
              <div className="mt-3.5 rounded-md bg-paper2 px-3 py-2.5 text-[11px] leading-6 text-muted">
                结果事件键：{run.result_item_key || '未记录'}。对应版本中的结果内容暂不可用。
              </div>
            ) : null}
          </article>
        )
      })}
    </div>
  )
}
