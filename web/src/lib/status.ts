import type { ContentStatus, FollowUpSummary, FollowRun, SectionStatus } from './types'

export type Tone = 'green' | 'orange' | 'yellow' | 'neutral' | 'purple' | 'danger'

export const toneClass: Record<Tone, string> = {
  green: 'bg-greenbg text-green',
  orange: 'bg-accentbg text-accentdark',
  yellow: 'bg-yellowbg text-yellow',
  neutral: 'bg-paper3 text-muted',
  purple: 'bg-purplebg text-purple',
  danger: 'bg-dangerbg text-danger',
}

export interface BadgeView {
  label: string
  tone: Tone
}

export function sectionStatusView(status: SectionStatus): BadgeView {
  if (status === 'ready') return { label: '完整', tone: 'green' }
  if (status === 'partial') return { label: '部分完成', tone: 'yellow' }
  return { label: '生成失败', tone: 'danger' }
}

export function contentStatusView(status: ContentStatus): BadgeView {
  if (status === 'complete') return { label: '完整', tone: 'green' }
  if (status === 'partial') return { label: '部分完成', tone: 'yellow' }
  return { label: '生成失败', tone: 'danger' }
}

export function followStatusView(follow: FollowUpSummary): BadgeView {
  const latest = follow.latest_run
  if (follow.mode === 'continuous') {
    if (follow.status === 'active') return { label: '持续关注中', tone: 'green' }
    if (follow.status === 'paused') return { label: '已暂停', tone: 'yellow' }
    return { label: '已取消', tone: 'neutral' }
  }
  if (follow.status === 'cancelled') return { label: '已取消', tone: 'neutral' }
  if (follow.status === 'completed') {
    if (latest?.status === 'no_update') return { label: '次日一次 · 无新进展', tone: 'yellow' }
    return { label: '次日一次 · 已完成', tone: 'orange' }
  }
  if (latest?.status === 'failed') return { label: '上次执行失败', tone: 'danger' }
  if (follow.retry_requested) return { label: '已请求重试', tone: 'yellow' }
  return { label: '等待下一次搜索', tone: 'yellow' }
}

export function runStatusView(run: FollowRun, followStatus?: FollowUpSummary['status']): BadgeView {
  if (run.status === 'pending') {
    if (followStatus === 'paused') return { label: '已暂停 · 等待恢复', tone: 'yellow' }
    if (followStatus === 'cancelled') return { label: '已取消 · 未执行', tone: 'neutral' }
    return { label: '等待 NAS 执行', tone: 'yellow' }
  }
  if (run.status === 'completed') return { label: '有新进展', tone: 'green' }
  if (run.status === 'no_update') return { label: '无新进展', tone: 'neutral' }
  return { label: '执行失败', tone: 'danger' }
}

export function followIsTerminal(follow: FollowUpSummary): boolean {
  return follow.status === 'completed' || follow.status === 'cancelled'
}

export function followCanRetry(follow: FollowUpSummary): boolean {
  return (
    follow.mode === 'once' &&
    follow.status === 'pending' &&
    follow.latest_run?.status === 'failed' &&
    !follow.retry_requested
  )
}
