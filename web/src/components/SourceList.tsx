import { ExternalLink } from 'lucide-react'
import type { Source } from '../lib/types'
import { formatTimestampDate } from '../lib/format'

export function SourceList({ sources, timezone }: { sources: Source[]; timezone: string }) {
  if (sources.length === 0) {
    return <p className="text-[11px] leading-6 text-faint">本事件暂无来源信息。</p>
  }
  return (
    <ol className="grid gap-2.5">
      {sources.map((source, index) => (
        <li
          key={source.id || source.source_key}
          className="flex items-start gap-2.5 text-[11px] leading-[1.6] text-muted"
        >
          <span className="grid h-[18px] w-[18px] flex-none place-items-center rounded-full border border-[#cfc9be] text-[9px] text-faint">
            {index + 1}
          </span>
          <span className="min-w-0">
            <a
              href={source.url}
              target="_blank"
              rel="noopener noreferrer nofollow"
              className="group inline-flex items-start gap-1 font-medium text-ink underline-offset-2 hover:text-accentdark hover:underline"
            >
              <span className="break-words">{source.title || source.site_name || '未命名来源'}</span>
              <ExternalLink
                className="mt-0.5 h-3 w-3 flex-none text-faint transition-colors group-hover:text-accentdark"
                aria-hidden="true"
              />
            </a>
            <span className="mt-0.5 block text-[10px] text-faint">
              {[
                source.site_name,
                source.published_at ? formatTimestampDate(source.published_at, timezone) : '',
                source.provider,
              ]
                .filter(Boolean)
                .join(' · ')}
            </span>
          </span>
        </li>
      ))}
    </ol>
  )
}
