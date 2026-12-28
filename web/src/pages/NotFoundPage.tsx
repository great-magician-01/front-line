import { Link } from 'react-router-dom'
import { EmptyState, buttonClass } from '../components/ui'

export function NotFoundPage() {
  return (
    <div className="mx-auto max-w-2xl px-5 py-20">
      <EmptyState
        title="页面不存在"
        description="你访问的页面可能已经移动，或者地址有误。"
        action={
          <Link to="/" className={buttonClass('primary', 'md')}>
            返回今日阅读
          </Link>
        }
      />
    </div>
  )
}
