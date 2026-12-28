import { useState } from 'react'
import { Link, Outlet, useLocation, useNavigate } from 'react-router-dom'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import * as DropdownMenu from '@radix-ui/react-dropdown-menu'
import { LogOut, Search } from 'lucide-react'
import { api, errorMessage, setCSRFToken } from '../lib/api'
import { cx } from '../lib/cn'
import { initials } from '../lib/format'
import { useAuth } from '../context/AuthContext'
import { useToast } from '../context/ToastContext'
import { SearchDialog } from './SearchDialog'
import { Spinner } from './ui'

const navItems = [
  { to: '/', label: '今日阅读', key: 'reader' },
  { to: '/archive', label: '新闻归档', key: 'archive' },
  { to: '/follow-ups', label: '我的关注', key: 'followups' },
]

function activeSection(pathname: string): string {
  if (pathname.startsWith('/archive')) return 'archive'
  if (pathname.startsWith('/follow-ups')) return 'followups'
  return 'reader'
}

export function Layout() {
  const { user, timezone } = useAuth()
  const { showToast } = useToast()
  const location = useLocation()
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const [searchOpen, setSearchOpen] = useState(false)
  const active = activeSection(location.pathname)

  const logout = useMutation({
    mutationFn: () => api.logout(),
    onSuccess: () => {
      setCSRFToken('')
      queryClient.setQueryData(['auth', 'me'], null)
      queryClient.removeQueries({ predicate: (q) => !(Array.isArray(q.queryKey) && q.queryKey[0] === 'auth') })
      navigate('/login', { replace: true })
    },
    onError: (error) => {
      showToast(errorMessage(error), 'error')
    },
  })

  return (
    <div className="flex min-h-screen flex-col bg-paper text-ink">
      <header className="sticky top-0 z-30 flex h-[66px] items-center justify-between gap-1.5 border-b border-line bg-paper px-3 sm:px-6 md:h-[76px] md:gap-2 lg:px-[38px]">
        <Link to="/" className="flex min-w-0 flex-none items-center gap-2 md:gap-3" aria-label="Front-line 首页">
          <span className="relative grid h-[27px] w-[27px] flex-none place-items-center rounded-full border-[1.5px] border-ink font-serif text-[14px] font-bold md:h-[34px] md:w-[34px] md:text-[17px]">
            F
            <span className="absolute -right-0.5 top-1 h-[5px] w-[5px] rounded-full bg-accent ring-2 ring-paper" />
          </span>
          <span className="leading-none">
            <span className="hidden font-serif text-[15px] font-bold tracking-[0.6px] text-ink min-[370px]:block md:text-[21px] md:tracking-[0.7px]">
              FRONTLINE
            </span>
            <span className="mt-1 hidden text-[8px] tracking-[2px] text-muted sm:block">PERSONAL INTELLIGENCE</span>
          </span>
        </Link>

        <nav aria-label="主导航" className="flex h-full items-center gap-0.5">
          {navItems.map((item) => {
            const isActive = active === item.key
            return (
              <Link
                key={item.key}
                to={item.to}
                aria-current={isActive ? 'page' : undefined}
                className={cx(
                  'relative flex h-full items-center whitespace-nowrap px-1.5 text-[10px] transition-colors sm:px-2 sm:text-[11px] md:px-[17px] md:text-[12px]',
                  isActive ? 'font-bold text-ink' : 'text-muted hover:text-ink',
                )}
              >
                {item.label}
                {isActive ? (
                  <span className="absolute bottom-0 left-1.5 right-1.5 h-[2px] bg-accent sm:left-2 sm:right-2 md:left-[17px] md:right-[17px]" />
                ) : null}
              </Link>
            )
          })}
        </nav>

        <div className="flex flex-none items-center gap-1.5 md:gap-3.5">
          <button
            type="button"
            aria-label="搜索新闻"
            onClick={() => setSearchOpen(true)}
            className="hidden h-8 w-8 place-items-center rounded-full text-muted transition-colors hover:bg-paper2 hover:text-ink sm:grid"
          >
            <Search className="h-[18px] w-[18px]" aria-hidden="true" />
          </button>
          <DropdownMenu.Root>
            <DropdownMenu.Trigger asChild>
              <button
                type="button"
                aria-label="账号菜单"
                className="grid h-[28px] w-[28px] place-items-center rounded-full bg-[#263e42] font-serif text-[10px] text-[#f7f3eb] md:h-[34px] md:w-[34px] md:text-[12px]"
              >
                {initials(user?.username ?? 'FL')}
              </button>
            </DropdownMenu.Trigger>
            <DropdownMenu.Portal>
              <DropdownMenu.Content
                align="end"
                sideOffset={8}
                className="z-40 min-w-[210px] rounded-lg border border-line bg-paper p-1.5 shadow-card animate-slideUp"
              >
                <div className="px-2.5 py-2">
                  <div className="text-[12px] font-semibold text-ink">{user?.username}</div>
                  <div className="mt-0.5 text-[10px] text-faint">时区 · {timezone}</div>
                </div>
                <DropdownMenu.Separator className="my-1 h-px bg-line" />
                <DropdownMenu.Item
                  disabled={logout.isPending}
                  onSelect={(event) => {
                    event.preventDefault()
                    logout.mutate()
                  }}
                  className="flex cursor-pointer items-center gap-2 rounded-md px-2.5 py-2 text-[11px] text-muted outline-none transition-colors hover:bg-paper2 hover:text-ink data-[highlighted]:bg-paper2 data-[highlighted]:text-ink"
                >
                  {logout.isPending ? (
                    <Spinner className="h-3.5 w-3.5" />
                  ) : (
                    <LogOut className="h-3.5 w-3.5" aria-hidden="true" />
                  )}
                  退出登录
                </DropdownMenu.Item>
              </DropdownMenu.Content>
            </DropdownMenu.Portal>
          </DropdownMenu.Root>
        </div>
      </header>

      <main className="flex-1">
        <Outlet />
      </main>

      <SearchDialog open={searchOpen} onOpenChange={setSearchOpen} />
    </div>
  )
}
