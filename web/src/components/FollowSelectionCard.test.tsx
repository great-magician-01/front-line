import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { FollowSelectionCard } from './FollowSelectionCard'

describe('FollowSelectionCard', () => {
  it('defaults to once, switches mode, passes note and supports cancel', async () => {
    const user = userEvent.setup()
    const saved: Array<{ mode: string; note: string }> = []
    let cancelled = 0
    render(
      <FollowSelectionCard
        anchor={{
          selected_text: '模型不再只是决定调用哪个工具',
          prefix: '',
          suffix: '',
          start_offset: 3,
          end_offset: 17,
        }}
        saving={false}
        onSave={(mode, note) => saved.push({ mode, note })}
        onCancel={() => (cancelled += 1)}
      />,
    )
    expect(screen.getByRole('radio', { name: /次日了解一次/ })).toHaveAttribute('aria-checked', 'true')
    await user.click(screen.getByRole('radio', { name: /持续关注/ }))
    expect(screen.getByRole('radio', { name: /持续关注/ })).toHaveAttribute('aria-checked', 'true')
    await user.type(screen.getByPlaceholderText(/重点看失败恢复/), '重点看失败恢复与校验')
    await user.click(screen.getByRole('button', { name: '保存关注' }))
    expect(saved).toEqual([{ mode: 'continuous', note: '重点看失败恢复与校验' }])
    await user.click(screen.getByRole('button', { name: '取消选择' }))
    expect(cancelled).toBe(1)
  })
})
