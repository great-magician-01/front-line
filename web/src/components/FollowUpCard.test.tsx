import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter } from 'react-router-dom'
import { FollowUpCard } from './FollowUpCard'
import type { FollowUpSummary } from '../lib/types'

const base: FollowUpSummary = {
  id: 'follow-1',
  document_version_id: 'gen-1',
  item_id: '11111111-2222-4333-8444-555555555555',
  item_title: '模型工具链进入协同推理阶段',
  edition_date: '2026-12-26',
  selected_text: '模型不再只是决定调用哪个工具，还开始决定何时停止调用。',
  prefix: '前文',
  suffix: '后文',
  start_offset: 10,
  end_offset: 30,
  note: '重点看失败恢复如何实现',
  mode: 'continuous',
  status: 'active',
  client_request_id: 'req-1',
  retry_requested: false,
  last_checked_at: '2026-12-27T07:04:00+08:00',
  created_at: '2026-12-22T09:00:00+08:00',
  updated_at: '2026-12-27T07:04:00+08:00',
  run_count: 2,
  result_count: 1,
  latest_run: {
    id: 'run-1',
    target_edition_date: '2026-12-27',
    status: 'completed',
    result_item_key: 'follow_1',
    result_generation_id: 'gen-result',
    result_title: '协同推理的新进展',
    attempt_number: 1,
    completed_at: '2026-12-27T07:04:00+08:00',
  },
}

function renderCard(
  follow: FollowUpSummary,
  handlers?: Partial<Record<'pause' | 'resume' | 'cancel' | 'edit' | 'retry', () => void>>,
) {
  return render(
    <MemoryRouter>
      <FollowUpCard
        follow={follow}
        timezone="Asia/Shanghai"
        onPause={handlers?.pause ?? (() => {})}
        onResume={handlers?.resume ?? (() => {})}
        onCancel={handlers?.cancel ?? (() => {})}
        onEditNote={handlers?.edit ?? (() => {})}
        onRetry={handlers?.retry ?? (() => {})}
      />
    </MemoryRouter>,
  )
}

describe('FollowUpCard', () => {
  it('shows continuous active state, note and latest result, and triggers pause', async () => {
    const user = userEvent.setup()
    let paused = 0
    renderCard(base, { pause: () => (paused += 1) })
    expect(screen.getByText('持续关注中')).toBeInTheDocument()
    expect(screen.getByText(/重点看失败恢复如何实现/)).toBeInTheDocument()
    expect(screen.getByText(/协同推理的新进展/)).toBeInTheDocument()
    expect(screen.getByText('已执行 2 次')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /重试/ })).not.toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: /暂停/ }))
    expect(paused).toBe(1)
    expect(screen.getByRole('link', { name: '查看结果' })).toHaveAttribute('href', '/follow-ups/follow-1')
  })

  it('offers resume when paused', async () => {
    const user = userEvent.setup()
    let resumed = 0
    renderCard({ ...base, status: 'paused', latest_run: undefined }, { resume: () => (resumed += 1) })
    expect(screen.getByText('已暂停')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: /恢复/ }))
    expect(resumed).toBe(1)
  })

  it('offers retry for a failed one-time follow-up and no edit after completion', async () => {
    const user = userEvent.setup()
    let retried = 0
    const failed: FollowUpSummary = {
      ...base,
      mode: 'once',
      status: 'pending',
      latest_run: {
        id: 'run-f',
        target_edition_date: '2026-12-27',
        status: 'failed',
        attempt_number: 1,
        last_error: '上游搜索超时',
      },
    }
    const { unmount } = renderCard(failed, { retry: () => (retried += 1) })
    expect(screen.getByText('上次执行失败')).toBeInTheDocument()
    expect(screen.getByText(/上游搜索超时/)).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: /重试/ }))
    expect(retried).toBe(1)
    unmount()

    renderCard({
      ...base,
      mode: 'once',
      status: 'completed',
      result_count: 1,
      latest_run: {
        id: 'run-d',
        target_edition_date: '2026-12-27',
        status: 'completed',
        result_title: '关注结果',
        attempt_number: 1,
      },
    })
    expect(screen.getByText('次日一次 · 已完成')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /编辑备注/ })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /取消/ })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /重试/ })).not.toBeInTheDocument()
  })
})
