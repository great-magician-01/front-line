import { useState } from 'react'
import { Bookmark, Sparkles } from 'lucide-react'
import type { FollowMode } from '../lib/types'
import type { SelectionAnchor } from '../lib/anchor'
import { charCount, truncateText } from '../lib/format'
import { cx } from '../lib/cn'
import { Button, Spinner } from './ui'

interface FollowSelectionCardProps {
  anchor: SelectionAnchor
  saving: boolean
  onSave: (mode: FollowMode, note: string) => void
  onCancel: () => void
}

export function FollowSelectionCard({ anchor, saving, onSave, onCancel }: FollowSelectionCardProps) {
  const [mode, setMode] = useState<FollowMode>('once')
  const [note, setNote] = useState('')

  return (
    <div className="rounded-[10px] border border-[#d8d1c5] bg-paper2 p-4">
      <div className="mb-1 flex items-center gap-2 text-[13px] font-bold text-ink">
        <Bookmark className="h-[15px] w-[15px] text-accent" aria-hidden="true" />
        关注这一段
      </div>
      <p className="mb-3 text-[10px] leading-5 text-muted">
        下次生成新闻前，AI 会额外检索这个主题。已选中 {charCount(anchor.selected_text)} 字。
      </p>
      <div className="mb-3 rounded-md bg-[#eee8dc] px-3 py-2.5 font-serif text-[12px] leading-[1.75] text-[#5f625c]">
        “{truncateText(anchor.selected_text, 120)}”
      </div>
      <div className="mb-2 text-[10px] text-muted">关注方式</div>
      <div role="radiogroup" aria-label="关注方式" className="mb-3 grid gap-2">
        <button
          type="button"
          role="radio"
          aria-checked={mode === 'once'}
          onClick={() => setMode('once')}
          className={cx(
            'flex items-start gap-2.5 rounded-[7px] border px-3 py-2.5 text-left transition-colors',
            mode === 'once'
              ? 'border-[#c77760] bg-[#f8ece5] text-ink'
              : 'border-[#d8d2c7] bg-paper text-muted hover:border-[#c3bcb0]',
          )}
        >
          <span
            aria-hidden="true"
            className={cx(
              'relative mt-0.5 h-3.5 w-3.5 flex-none rounded-full border',
              mode === 'once' ? 'border-accent' : 'border-[#aaa79e]',
            )}
          >
            {mode === 'once' ? <span className="absolute inset-[3px] rounded-full bg-accent" /> : null}
          </span>
          <span>
            <strong className="block text-[11px] font-semibold">次日了解一次</strong>
            <small className="mt-0.5 block text-[9px] leading-4 text-faint">只在下一次每日任务中追加搜索</small>
          </span>
        </button>
        <button
          type="button"
          role="radio"
          aria-checked={mode === 'continuous'}
          onClick={() => setMode('continuous')}
          className={cx(
            'flex items-start gap-2.5 rounded-[7px] border px-3 py-2.5 text-left transition-colors',
            mode === 'continuous'
              ? 'border-[#c77760] bg-[#f8ece5] text-ink'
              : 'border-[#d8d2c7] bg-paper text-muted hover:border-[#c3bcb0]',
          )}
        >
          <span
            aria-hidden="true"
            className={cx(
              'relative mt-0.5 h-3.5 w-3.5 flex-none rounded-full border',
              mode === 'continuous' ? 'border-accent' : 'border-[#aaa79e]',
            )}
          >
            {mode === 'continuous' ? <span className="absolute inset-[3px] rounded-full bg-accent" /> : null}
          </span>
          <span>
            <strong className="block text-[11px] font-semibold">持续关注</strong>
            <small className="mt-0.5 block text-[9px] leading-4 text-faint">每天检查新进展，直到手动暂停</small>
          </span>
        </button>
      </div>
      <label className="mb-2 block text-[10px] text-muted">
        想具体了解什么？（可选）
        <textarea
          value={note}
          onChange={(event) => setNote(event.target.value)}
          maxLength={1000}
          rows={3}
          placeholder="例如：重点看失败恢复如何实现"
          className="mt-1.5 block w-full resize-none rounded-[7px] border border-[#d8d2c7] bg-paper px-2.5 py-2 text-[11px] leading-5 text-ink outline-none transition-colors placeholder:text-faint focus:border-accent"
        />
      </label>
      <div className="mb-2 flex items-center justify-between text-[9px] text-faint">
        <span className="inline-flex items-center gap-1">
          <Sparkles className="h-3 w-3 text-accent" aria-hidden="true" />
          保存后将进入 NAS 下一次拉取队列
        </span>
        <span>{charCount(note)} / 1000</span>
      </div>
      <Button
        variant="primary"
        size="md"
        className="w-full"
        disabled={saving}
        onClick={() => onSave(mode, note.trim())}
      >
        {saving ? (
          <>
            <Spinner className="border-[rgba(255,255,255,0.4)] border-t-white" /> 正在保存…
          </>
        ) : (
          '保存关注'
        )}
      </Button>
      <Button variant="ghost" size="md" className="mt-1 w-full" disabled={saving} onClick={onCancel}>
        取消选择
      </Button>
    </div>
  )
}
