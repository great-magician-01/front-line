import { lazy, Suspense, useState } from 'react'
import { QueryClient, QueryClientProvider, useQuery } from '@tanstack/react-query'
import { BrowserRouter, Link, Navigate, Route, Routes, useLocation, useParams } from 'react-router-dom'
import { Newspaper } from 'lucide-react'
import { api, ApiError, errorMessage } from './lib/api'
import { AuthProvider, useAuth } from './context/AuthContext'
import { ToastProvider } from './context/ToastContext'
import { Layout } from './components/Layout'
import { buttonClass, EmptyState, ErrorState, PageLoader } from './components/ui'

const LoginPage = lazy(() => import('./pages/LoginPage').then((m) => ({ default: m.LoginPage })))
const ReaderPage = lazy(() => import('./pages/ReaderPage').then((m) => ({ default: m.ReaderPage })))
const ArticlePage = lazy(() => import('./pages/ArticlePage').then((m) => ({ default: m.ArticlePage })))
const ArchivePage = lazy(() => import('./pages/ArchivePage').then((m) => ({ default: m.ArchivePage })))
const FollowUpsPage = lazy(() => import('./pages/FollowUpsPage').then((m) => ({ default: m.FollowUpsPage })))
const FollowUpDetailPage = lazy(() =>
  import('./pages/FollowUpDetailPage').then((m) => ({ default: m.FollowUpDetailPage })),
)
const NotFoundPage = lazy(() => import('./pages/NotFoundPage').then((m) => ({ default: m.NotFoundPage })))

function makeQueryClient(): QueryClient {
  return new QueryClient({
    defaultOptions: {
      queries: {
        retry: (failureCount, error) => {
          if (error instanceof ApiError && error.status >= 400 && error.status < 500) return false
          return failureCount < 2
        },
        refetchOnWindowFocus: true,
        staleTime: 15_000,
      },
    },
  })
}

function RouteFallback() {
  return (
    <div className="paper-grain min-h-[60vh]">
      <PageLoader label="正在载入页面…" />
    </div>
  )
}

function ProtectedShell() {
  const { status, error, retry } = useAuth()
  const location = useLocation()
  if (status === 'loading') {
    return (
      <div className="paper-grain min-h-screen">
        <PageLoader label="正在检查登录状态…" />
      </div>
    )
  }
  if (status === 'error') {
    return (
      <div className="paper-grain flex min-h-screen items-center justify-center px-5">
        <ErrorState title="无法连接 Front-line" message={errorMessage(error)} onRetry={() => void retry()} />
      </div>
    )
  }
  if (status === 'anonymous') {
    return <Navigate to="/login" replace state={{ from: location.pathname + location.search }} />
  }
  return (
    <ToastProvider>
      <Layout />
    </ToastProvider>
  )
}

function ArticleRoute() {
  const { itemId } = useParams()
  return <ArticlePage key={itemId ?? 'none'} />
}

function HomeRedirect() {
  const editionsQuery = useQuery({
    queryKey: ['editions', 'latest'],
    queryFn: ({ signal }) => api.editions(1, 0, signal),
  })
  if (editionsQuery.isPending) return <PageLoader label="正在寻找最近一期…" />
  if (editionsQuery.isError) {
    return (
      <div className="mx-auto max-w-2xl px-5 py-16">
        <ErrorState message={errorMessage(editionsQuery.error)} onRetry={() => void editionsQuery.refetch()} />
      </div>
    )
  }
  const latest = editionsQuery.data?.items[0]
  if (!latest) {
    return (
      <div className="mx-auto max-w-2xl px-5 py-16">
        <EmptyState
          icon={<Newspaper className="h-[18px] w-[18px]" aria-hidden="true" />}
          title="还没有已发布的新闻包"
          description="等待 Foundation 完成首次同步并发布后，这里会自动出现最近一期简报。云端不会用示例内容冒充真实新闻。"
          action={
            <Link to="/archive" className={buttonClass('secondary', 'md')}>
              查看归档
            </Link>
          }
        />
      </div>
    )
  }
  return <Navigate to={'/editions/' + latest.edition_date} replace />
}

export default function App() {
  const [queryClient] = useState(makeQueryClient)
  return (
    <QueryClientProvider client={queryClient}>
      <AuthProvider>
        <BrowserRouter>
          <Suspense fallback={<RouteFallback />}>
            <Routes>
              <Route path="/login" element={<LoginPage />} />
              <Route element={<ProtectedShell />}>
                <Route index element={<HomeRedirect />} />
                <Route path="editions/:date" element={<ReaderPage />} />
                <Route path="editions/:date/items/:itemId" element={<ArticleRoute />} />
                <Route path="archive" element={<ArchivePage />} />
                <Route path="follow-ups" element={<FollowUpsPage />} />
                <Route path="follow-ups/:id" element={<FollowUpDetailPage />} />
                <Route path="*" element={<NotFoundPage />} />
              </Route>
            </Routes>
          </Suspense>
        </BrowserRouter>
      </AuthProvider>
    </QueryClientProvider>
  )
}
