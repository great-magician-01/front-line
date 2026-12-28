import { useState, type FormEvent } from 'react'
import { Navigate, useLocation, useNavigate } from 'react-router-dom'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { ArrowRight, Bookmark, FileText, ShieldCheck } from 'lucide-react'
import { api, errorMessage, setCSRFToken } from '../lib/api'
import { useAuth } from '../context/AuthContext'
import { Button, ErrorState, PageLoader, Spinner } from '../components/ui'

interface LoginLocationState {
  from?: unknown
}

export function LoginPage() {
  const { status, error, retry } = useAuth()
  const location = useLocation()
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [formError, setFormError] = useState('')

  const state = location.state as LoginLocationState | null
  const from =
    typeof state?.from === 'string' && state.from.startsWith('/') && !state.from.startsWith('//') ? state.from : '/'

  const login = useMutation({
    mutationFn: (input: { username: string; password: string }) => api.login(input.username, input.password),
    onSuccess: (data) => {
      queryClient.removeQueries({ predicate: (q) => !(Array.isArray(q.queryKey) && q.queryKey[0] === 'auth') })
      queryClient.setQueryData(['auth', 'me'], data)
      setCSRFToken(data.csrf_token)
      navigate(from, { replace: true })
    },
  })

  if (status === 'loading') return <PageLoader label="正在检查登录状态…" />
  if (status === 'error') {
    const message = errorMessage(error)
    return (
      <div className="paper-grain flex min-h-screen items-center justify-center px-5">
        <ErrorState title="无法连接 Front-line" message={message} onRetry={() => void retry()} />
      </div>
    )
  }
  if (status === 'authenticated') return <Navigate to={from} replace />

  const submit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    if (!username.trim() || !password) {
      setFormError('请输入用户名和密码')
      return
    }
    setFormError('')
    login.mutate({ username: username.trim(), password })
  }

  const errorText = formError || (login.isError ? errorMessage(login.error) : '')

  return (
    <div className="paper-grain flex min-h-screen flex-col text-ink">
      <header className="flex items-center justify-between px-5 py-5 sm:px-8 lg:px-12">
        <span className="flex items-center gap-3">
          <span className="relative grid h-[34px] w-[34px] place-items-center rounded-full border-[1.5px] border-ink font-serif text-[17px] font-bold">
            F
            <span className="absolute -right-0.5 top-1 h-[5px] w-[5px] rounded-full bg-accent ring-2 ring-paper" />
          </span>
          <span className="leading-none">
            <span className="block font-serif text-[20px] font-bold tracking-[0.7px]">FRONTLINE</span>
            <span className="mt-1 block text-[8px] tracking-[2px] text-muted">PERSONAL INTELLIGENCE</span>
          </span>
        </span>
        <span className="rounded-full border border-line bg-paper px-3 py-1.5 text-[10px] text-muted">
          云端阅读与关注
        </span>
      </header>

      <main className="mx-auto grid w-full max-w-5xl flex-1 items-center gap-10 px-5 pb-12 pt-6 sm:px-8 lg:grid-cols-[minmax(0,1fr)_380px] lg:gap-16 lg:px-12">
        <section className="animate-slideUp">
          <div className="mb-4 text-[10px] font-bold tracking-[2px] text-accent">YOUR DAILY BRIEFING</div>
          <h1 className="max-w-[520px] font-serif text-[34px] font-medium leading-[1.35] tracking-[-0.5px] text-ink sm:text-[44px]">
            把每天的新闻，
            <br />
            读成自己的线索。
          </h1>
          <p className="mt-5 max-w-[480px] text-[13px] leading-7 text-muted">
            Front-line 接收由本地 Foundation 生成的每日 AI 与 ACG
            新闻包。读到值得追问的句子时，划词留下问题；第二天的简报会替你继续查下去。
          </p>
          <ul className="mt-8 grid gap-3.5 text-[12px] text-muted">
            <li className="flex items-start gap-3">
              <span className="mt-0.5 grid h-7 w-7 flex-none place-items-center rounded-full bg-paper2 text-accent">
                <FileText className="h-3.5 w-3.5" aria-hidden="true" />
              </span>
              <span>
                <strong className="block font-semibold text-ink">每日简报与详细整理</strong>
                分类主线、事件背景、关键事实与真实来源链接，一次读清。
              </span>
            </li>
            <li className="flex items-start gap-3">
              <span className="mt-0.5 grid h-7 w-7 flex-none place-items-center rounded-full bg-greenbg text-green">
                <Bookmark className="h-3.5 w-3.5" aria-hidden="true" />
              </span>
              <span>
                <strong className="block font-semibold text-ink">一次了解，或持续追踪</strong>
                为划词补充具体问题；持续主题只推送实质新进展，不重复改写旧闻。
              </span>
            </li>
            <li className="flex items-start gap-3">
              <span className="mt-0.5 grid h-7 w-7 flex-none place-items-center rounded-full bg-accentbg text-accentdark">
                <ShieldCheck className="h-3.5 w-3.5" aria-hidden="true" />
              </span>
              <span>
                <strong className="block font-semibold text-ink">来源可追溯，材料留在本地</strong>
                云端只保存 AI 整理与来源索引，原始搜索响应与网页正文留在你的 NAS。
              </span>
            </li>
          </ul>
        </section>

        <section className="w-full rounded-2xl border border-line bg-paper p-6 shadow-soft sm:p-8 animate-slideUp">
          <div className="mb-1 text-[10px] font-bold tracking-[1.7px] text-accent">SIGN IN</div>
          <h2 className="font-serif text-[26px] font-semibold text-ink">登录阅读器</h2>
          <p className="mt-1.5 text-[12px] leading-6 text-muted">
            使用你的单用户账号继续。登录状态由可撤销的会话 Cookie 管理。
          </p>
          <form onSubmit={submit} className="mt-6 grid gap-4" noValidate>
            <label className="grid gap-1.5 text-[11px] font-semibold text-ink">
              用户名
              <input
                name="username"
                autoComplete="username"
                autoCapitalize="none"
                value={username}
                onChange={(event) => setUsername(event.target.value)}
                className="h-11 rounded-lg border border-line bg-paper px-3 text-[13px] font-normal text-ink outline-none transition-colors placeholder:text-faint focus:border-accent"
                placeholder="输入管理员用户名"
              />
            </label>
            <label className="grid gap-1.5 text-[11px] font-semibold text-ink">
              密码
              <input
                name="password"
                type="password"
                autoComplete="current-password"
                value={password}
                onChange={(event) => setPassword(event.target.value)}
                className="h-11 rounded-lg border border-line bg-paper px-3 text-[13px] font-normal text-ink outline-none transition-colors placeholder:text-faint focus:border-accent"
                placeholder="输入密码"
              />
            </label>
            {errorText ? (
              <div
                role="alert"
                className="rounded-lg border border-danger bg-dangerbg px-3 py-2.5 text-[12px] leading-5 text-danger"
              >
                {errorText}
              </div>
            ) : null}
            <Button type="submit" variant="primary" size="md" disabled={login.isPending} className="h-11 w-full">
              {login.isPending ? (
                <>
                  <Spinner className="border-[rgba(255,255,255,0.4)] border-t-white" /> 正在登录…
                </>
              ) : (
                <>
                  进入 Front-line <ArrowRight className="h-3.5 w-3.5" aria-hidden="true" />
                </>
              )}
            </Button>
          </form>
          <p className="mt-5 border-t border-line pt-4 text-[10px] leading-5 text-faint">
            首次部署时，请使用启动终端显示的 admin 初始密码登录；该密码仅显示一次，后续重启不会再次显示。
          </p>
        </section>
      </main>

      <footer className="px-5 pb-6 text-center text-[10px] text-faint sm:px-8">
        Front-line · 阅读与关注 · 由本地 Foundation 提供内容
      </footer>
    </div>
  )
}
