import { useState } from 'react'
import * as Dialog from '@radix-ui/react-dialog'
import { useQuery } from '@tanstack/react-query'
import { Link } from 'react-router-dom'
import { FileText, Search, X } from 'lucide-react'
import { api, errorMessage } from '../lib/api'
import { formatMonthDay, sectionLabel } from '../lib/format'
import { useDebouncedValue } from '../lib/hooks'
import { Spinner } from './ui'

export function SearchDialog({ open, onOpenChange }: { open: boolean; onOpenChange: (open: boolean) => void }) {
  const [query, setQuery] = useState('')
  const trimmed = query.trim()
  const debounced = useDebouncedValue(trimmed, 240)
  const searchQuery = useQuery({
    queryKey: ['search', debounced],
    queryFn: ({ signal }) => api.search(debounced, signal),
    enabled: open && debounced.length > 0,
    retry: false,
  })
  const items = searchQuery.data?.items ?? []

  const handleOpenChange = (next: boolean) => {
    if (!next) setQuery('')
    onOpenChange(next)
  }

  return (
    <Dialog.Root open={open} onOpenChange={handleOpenChange}>
      <Dialog.Portal>
        <Dialog.Overlay className="fixed inset-0 z-50 bg-[rgba(30,42,48,0.45)] animate-fadeIn" />
        <Dialog.Content className="fixed left-1/2 top-[10vh] z-50 flex max-h-[78vh] w-[calc(100vw-1.5rem)] max-w-xl -translate-x-1/2 flex-col overflow-hidden rounded-xl border border-line bg-paper shadow-card animate-slideUp sm:top-[14vh]">
          <Dialog.Title className="sr-only">搜索新闻</Dialog.Title>
          <Dialog.Description className="sr-only">在已发布新闻包的事件标题与摘要中搜索</Dialog.Description>
          <div className="flex items-center gap-2.5 border-b border-line px-4 py-3.5">
            <Search className="h-4 w-4 flex-none text-faint" aria-hidden="true" />
            <input
              autoFocus
              value={query}
              onChange={(event) => setQuery(event.target.value)}
              placeholder="搜索标题或摘要，例如：模型、动画、游戏…"
              aria-label="搜索关键词"
              className="min-w-0 flex-1 bg-transparent text-[13px] text-ink outline-none placeholder:text-faint"
            />
            {searchQuery.isFetching ? <Spinner className="h-3.5 w-3.5" /> : null}
            <Dialog.Close asChild>
              <button
                type="button"
                aria-label="关闭搜索"
                className="rounded-full p-1.5 text-faint transition-colors hover:bg-paper2 hover:text-ink"
              >
                <X className="h-4 w-4" aria-hidden="true" />
              </button>
            </Dialog.Close>
          </div>
          <div className="min-h-[130px] overflow-y-auto px-2 py-2">
            {trimmed.length === 0 ? (
              <div className="px-3 py-8 text-center text-[12px] leading-6 text-muted">
                输入关键词，搜索已发布新闻包中的事件标题与摘要。
              </div>
            ) : searchQuery.isError ? (
              <div className="px-3 py-8 text-center text-[12px] leading-6 text-danger">
                {errorMessage(searchQuery.error)}
              </div>
            ) : searchQuery.isPending || debounced !== trimmed ? (
              <div className="flex items-center justify-center gap-2 px-3 py-8 text-[12px] text-muted">
                <Spinner /> 正在搜索…
              </div>
            ) : items.length === 0 ? (
              <div className="px-3 py-8 text-center text-[12px] leading-6 text-muted">
                没有找到与「{trimmed}」相关的新闻。
              </div>
            ) : (
              <ul className="grid gap-0.5">
                {items.map((item) => (
                  <li key={item.id}>
                    <Link
                      to={'/editions/' + item.edition_date + '/items/' + item.id}
                      onClick={() => handleOpenChange(false)}
                      className="flex items-start gap-3 rounded-lg px-3 py-2.5 transition-colors hover:bg-paper2"
                    >
                      <FileText className="mt-0.5 h-4 w-4 flex-none text-faint" aria-hidden="true" />
                      <span className="min-w-0">
                        <span className="mb-1 flex flex-wrap items-center gap-x-2 gap-y-0.5 text-[10px] text-faint">
                          <span className="font-semibold text-accentdark">{sectionLabel(item.section_kind)}</span>
                          <span>{formatMonthDay(item.edition_date)}</span>
                          <span>{item.source_count} 个来源</span>
                        </span>
                        <span className="block text-[13px] font-semibold leading-6 text-ink">{item.title}</span>
                        {item.summary ? (
                          <span className="mt-0.5 line-clamp-2 block text-[11px] leading-5 text-muted">
                            {item.summary}
                          </span>
                        ) : null}
                      </span>
                    </Link>
                  </li>
                ))}
              </ul>
            )}
          </div>
          <div className="border-t border-line bg-paper2 px-4 py-2 text-[10px] text-faint">
            只搜索当前已发布的新闻版本；按 Esc 关闭。
          </div>
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  )
}
