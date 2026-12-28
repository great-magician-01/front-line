import { createContext, useContext, useEffect, useMemo, type ReactNode } from 'react'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { api, isUnauthenticated, setCSRFToken, setUnauthorizedHandler } from '../lib/api'
import type { User } from '../lib/types'

export type AuthStatus = 'loading' | 'authenticated' | 'anonymous' | 'error'

interface AuthContextValue {
  status: AuthStatus
  user: User | null
  timezone: string
  csrfToken: string
  error: unknown
  retry: () => Promise<unknown>
}

const AuthContext = createContext<AuthContextValue | null>(null)

export function AuthProvider({ children }: { children: ReactNode }) {
  const queryClient = useQueryClient()
  const query = useQuery({
    queryKey: ['auth', 'me'],
    queryFn: ({ signal }) => api.me(signal),
    retry: false,
    staleTime: 60_000,
    refetchOnWindowFocus: true,
  })

  const data = query.data ?? null

  useEffect(() => {
    setCSRFToken(data?.csrf_token ?? '')
  }, [data?.csrf_token])

  useEffect(() => {
    setUnauthorizedHandler(() => {
      setCSRFToken('')
      queryClient.setQueryData(['auth', 'me'], null)
      queryClient.removeQueries({ predicate: (q) => !(Array.isArray(q.queryKey) && q.queryKey[0] === 'auth') })
    })
    return () => setUnauthorizedHandler(null)
  }, [queryClient])

  const status: AuthStatus = data
    ? 'authenticated'
    : query.isPending
      ? 'loading'
      : query.isError && !isUnauthenticated(query.error)
        ? 'error'
        : 'anonymous'

  const queryError = query.error
  const refetch = query.refetch
  const value = useMemo<AuthContextValue>(
    () => ({
      status,
      user: data?.user ?? null,
      timezone: data?.timezone ?? 'Asia/Shanghai',
      csrfToken: data?.csrf_token ?? '',
      error: queryError,
      retry: () => refetch(),
    }),
    [status, data, queryError, refetch],
  )

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}

export function useAuth(): AuthContextValue {
  const value = useContext(AuthContext)
  if (!value) throw new Error('useAuth must be used inside AuthProvider')
  return value
}
