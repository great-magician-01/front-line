import { useState } from 'react'
import type { FollowUpSummary } from '../lib/types'
import { charCount, formatMonthDay, truncateText } from '../lib/format'
import { AppDialog, Button, Spinner } from './ui'

export function FollowNoteDialog({
  follow,
  saving,
  onClose,
  onSave,
}: {
  follow: FollowUpSummary
  saving: boolean
  onClose: () => void
  onSave: (note: string) => void
}) {
  const [note, setNote] = useState(follow.note)
  return (
    <AppDialog
      open
      onOpenChange={(open) => {
        if (!open && !saving) onClose()
      }}
      title="编辑备注"
      description="备注会随关注任务一起交给 Foundation，用于补充你想了解的重点。"
      footer={
        <>
          <Button variant="secondary" size="md" disabled={saving} onClick={onClose}>
            取消
          </Button>
          <Button variant="primary" size="md" disabled={saving} onClick={() => onSave(note.trim())}>
            {saving ? (
              <>
                <Spinner className="border-[rgba(255,255,255,0.4)] border-t-white" /> 保存中…
              </>
            ) : (
              '保存备注'
            )}
          </Button>
        </>
      }
    >
      <div className="mb-3 rounded-md bg-paper2 px-3 py-2.5 text-[11px] leading-6 text-muted">
        来自 {formatMonthDay(follow.edition_date)} 的划词：「{truncateText(follow.selected_text, 80)}」
      </div>
      <label className="block text-[11px] font-semibold text-ink">
        想具体了解什么？
        <textarea
          autoFocus
          value={note}
          onChange={(event) => setNote(event.target.value)}
          maxLength={1000}
          rows={5}
          placeholder="可以留空以清除备注"
          className="mt-2 block w-full resize-none rounded-lg border border-line bg-paper px-3 py-2.5 text-[12px] font-normal leading-6 text-ink outline-none transition-colors placeholder:text-faint focus:border-accent"
        />
      </label>
      <div className="mt-1 text-right text-[10px] text-faint">{charCount(note)} / 1000</div>
    </AppDialog>
  )
}

export function FollowCancelDialog({
  follow,
  saving,
  onClose,
  onConfirm,
}: {
  follow: FollowUpSummary
  saving: boolean
  onClose: () => void
  onConfirm: () => void
}) {
  return (
    <AppDialog
      open
      onOpenChange={(open) => {
        if (!open && !saving) onClose()
      }}
      title="取消这条关注？"
      description="取消后不会再创建新的检查任务，已有的执行记录和结果会继续保留。"
      footer={
        <>
          <Button variant="secondary" size="md" disabled={saving} onClick={onClose}>
            保留关注
          </Button>
          <Button variant="danger" size="md" disabled={saving} onClick={onConfirm}>
            {saving ? (
              <>
                <Spinner /> 正在取消…
              </>
            ) : (
              '确认取消'
            )}
          </Button>
        </>
      }
    >
      <div className="rounded-lg border border-line bg-paper2 px-4 py-3">
        <div className="text-[12px] font-semibold leading-6 text-ink">{follow.item_title || '划词关注'}</div>
        <div className="mt-1 text-[11px] leading-6 text-muted">「{truncateText(follow.selected_text, 100)}」</div>
      </div>
    </AppDialog>
  )
}
