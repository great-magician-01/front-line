import { createContext, useCallback, useContext, useMemo, useRef, useState, type ReactNode } from 'react'
import { CircleAlert, CircleCheck, Info } from 'lucide-react'
import { cx } from '../lib/cn'

type ToastTone = 'success' | 'error' | 'info'

interface ToastItem {
  id: number
  text: string
  tone: ToastTone
}

interface ToastContextValue {
  showToast: (text: string, tone?: ToastTone) => void
}

const ToastContext = createContext<ToastContextValue | null>(null)

export function ToastProvider({ children }: { children: ReactNode }) {
  const [toasts, setToasts] = useState<ToastItem[]>([])
  const sequence = useRef(0)

  const remove = useCallback((id: number) => {
    setToasts((prev) => prev.filter((item) => item.id !== id))
  }, [])

  const showToast = useCallback(
    (text: string, tone: ToastTone = 'success') => {
      sequence.current += 1
      const id = sequence.current
      setToasts((prev) => [...prev.slice(-2), { id, text, tone }])
      window.setTimeout(() => remove(id), 3800)
    },
    [remove],
  )

  const value = useMemo(() => ({ showToast }), [showToast])

  return (
    <ToastContext.Provider value={value}>
      {children}
      <div
        role="status"
        aria-live="polite"
        className="pointer-events-none fixed inset-x-4 bottom-4 z-[70] flex flex-col items-end gap-2 sm:inset-x-auto sm:bottom-6 sm:right-7"
      >
        {toasts.map((toast) => (
          <div
            key={toast.id}
            className={cx(
              'pointer-events-auto flex max-w-full items-start gap-2.5 rounded-lg border bg-[#263e42] px-4 py-3 text-[12px] leading-5 text-white shadow-card animate-slideUp sm:max-w-sm',
              toast.tone === 'error' ? 'border-[#9a5b4c]' : 'border-[#476064]',
            )}
          >
            {toast.tone === 'error' ? (
              <CircleAlert className="mt-0.5 h-4 w-4 flex-none text-[#f3c2b4]" aria-hidden="true" />
            ) : toast.tone === 'info' ? (
              <Info className="mt-0.5 h-4 w-4 flex-none text-[#b9d8ee]" aria-hidden="true" />
            ) : (
              <CircleCheck className="mt-0.5 h-4 w-4 flex-none text-[#a9d6c8]" aria-hidden="true" />
            )}
            <span className="min-w-0 break-words">{toast.text}</span>
          </div>
        ))}
      </div>
    </ToastContext.Provider>
  )
}

export function useToast(): ToastContextValue {
  const value = useContext(ToastContext)
  if (!value) throw new Error('useToast must be used inside ToastProvider')
  return value
}
